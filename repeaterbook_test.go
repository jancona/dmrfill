package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRepeaterBookResultMixedTypes(t *testing.T) {
	// RepeaterBook switches fields between strings and numbers without notice.
	data := `{"count":1,"results":[{
		"State ID":"47","Rptr ID":1234,"Frequency":146.94,"Input Freq":"146.34000",
		"PL":"100.0","TSQ":null,"Nearest City":"Nashville","State":"Tennessee",
		"Precise":"1","DMR":"No","DMR Color Code":"","DMR ID":3112345,
		"M17 CAN":7,"Tetra MCC":310,"YSF DSC":true}]}`
	var res RepeaterBookResults
	if err := json.Unmarshal([]byte(data), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	r := res.Results[0]
	for _, c := range []struct {
		name string
		got  flexString
		want string
	}{
		{"RptrID", r.RptrID, "1234"},
		{"Frequency", r.Frequency, "146.94"},
		{"InputFreq", r.InputFreq, "146.34000"},
		{"TSQ", r.TSQ, ""},
		{"Precise", r.Precise, "1"},
		{"DMRColorCode", r.DMRColorCode, ""},
		{"DMRID", r.DMRID, "3112345"},
		{"M17CAN", r.M17CAN, "7"},
		{"TetraMCC", r.TetraMCC, "310"},
		{"YSFDSC", r.YSFDSC, "true"},
	} {
		if string(c.got) != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
	if !MatchesRepeaterBook(filter{key: "nearest city", value: []string{"Nashville"}}, reflect.ValueOf(r)) {
		t.Error("filter on Nearest City did not match")
	}
}

func TestFlexStringRejectsObjects(t *testing.T) {
	var f flexString
	if err := json.Unmarshal([]byte(`{"a":1}`), &f); err == nil {
		t.Error("expected error for object value")
	}
}

// Following a redirect would forward X-RB-App-Token to the redirect target.
func TestRepeaterBookClientDoesNotFollowRedirects(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		var targetHits atomic.Int32
		target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			targetHits.Add(1)
		}))
		origin := httptest.NewServer(http.RedirectHandler(target.URL, status))

		req, err := http.NewRequest("GET", origin.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-RB-App-Token", "test-token")
		req.Header.Set("Cache-Control", "no-store") // keep test responses out of the user's cache
		resp, err := repeaterBookHttpClient.Do(req)
		if err != nil {
			t.Fatalf("%d: %v", status, err)
		}
		resp.Body.Close()
		if resp.StatusCode != status {
			t.Errorf("got status %d, want %d", resp.StatusCode, status)
		}
		if n := targetHits.Load(); n != 0 {
			t.Errorf("%d: redirect target received %d requests, want 0", status, n)
		}
		origin.Close()
		target.Close()
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The credit line must appear without -v, and never on stdout, which is
// reserved for codeplug data.
func TestQueryRepeaterBookAttribution(t *testing.T) {
	oldClient, oldStdout, oldStderr := repeaterBookHttpClient, os.Stdout, os.Stderr
	t.Cleanup(func() {
		repeaterBookHttpClient, os.Stdout, os.Stderr = oldClient, oldStdout, oldStderr
	})
	repeaterBookHttpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(`{"count":0,"results":[]}`)),
			Request:    r,
		}, nil
	})}

	dir := t.TempDir()
	outPath, errPath := filepath.Join(dir, "stdout"), filepath.Join(dir, "stderr")
	outFile, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer outFile.Close()
	errFile, err := os.Create(errPath)
	if err != nil {
		t.Fatal(err)
	}
	defer errFile.Close()
	os.Stdout, os.Stderr = outFile, errFile

	if _, err := QueryRepeaterBook(nil); err != nil {
		t.Fatal(err)
	}

	stdout, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.ReadFile(errPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(stdout) != 0 {
		t.Errorf("unexpected stdout: %q", stdout)
	}
	if got, want := string(stderr), repeaterBookAttribution+"\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// RepeaterBook treats any dunit other than "k", including "km", as miles.
func TestQueryRepeaterBookProximityUnits(t *testing.T) {
	oldRB, oldCaching := repeaterBookHttpClient, cachingHttpClient
	oldLocation, oldRadius, oldUnits := location, radius, radiusUnits
	t.Cleanup(func() {
		repeaterBookHttpClient, cachingHttpClient = oldRB, oldCaching
		location, radius, radiusUnits = oldLocation, oldRadius, oldUnits
	})

	var query url.Values
	stub := func(body string, onRequest func(*http.Request)) *http.Client {
		return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			onRequest(r)
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    r,
			}, nil
		})}
	}
	cachingHttpClient = stub(`{"totalResultsCount":1,"geonames":[{"lat":"41.824","lng":"-71.4128"}]}`, func(*http.Request) {})
	repeaterBookHttpClient = stub(`{"count":0,"results":[]}`, func(r *http.Request) { query = r.URL.Query() })

	for _, c := range []struct {
		units, wantDist string
	}{
		{"miles", "40.233600"},
		{"km", "25.000000"},
	} {
		location, radius, radiusUnits = "Providence, RI", 25, c.units
		if _, err := QueryRepeaterBook(nil); err != nil {
			t.Fatal(err)
		}
		if got := query.Get("dunit"); got != "k" {
			t.Errorf("%s: dunit = %q, want %q", c.units, got, "k")
		}
		if got := query.Get("dist"); got != c.wantDist {
			t.Errorf("%s: dist = %q, want %q", c.units, got, c.wantDist)
		}
	}
}

func TestRepeaterBookAreaList(t *testing.T) {
	for _, c := range []struct {
		name    string
		filters []string
		row     bool
		want    string // "param=value", or empty if a list can't be used
	}{
		{"states", []string{"state=Oregon,Washington", "mode=analog"}, false, "state_ids=41,53"},
		{"leading zero and province", []string{"state=California,British Columbia"}, false, "state_ids=06,CA02"},
		{"locally filtered fields", []string{"state=Maine,New Hampshire", "band=2m,70cm", "county=York,Cumberland"}, false, "state_ids=23,33"},
		{"duplicates", []string{"state=Maine,Maine"}, false, "state_ids=23"},
		{"five states", []string{"state=Maine,Vermont,Ohio,Utah,Iowa"}, false, "state_ids=23,50,39,49,19"},
		{"six states", []string{"state=Maine,Vermont,Ohio,Utah,Iowa,Texas"}, false, ""},
		{"countries", []string{"country=Italy,Austria"}, true, "countries=IT,AT"},
		{"country name and code", []string{"country=Italy,AT"}, true, "countries=IT,AT"},
		{"single state", []string{"state=Maine"}, false, ""},
		{"no area", []string{"mode=analog"}, false, ""},
		{"unknown state", []string{"state=Maine,Atlantis"}, false, ""},
		{"with callsign", []string{"state=Maine,Vermont", "callsign=W1ABC"}, false, ""},
		{"with single county", []string{"state=Maine,Vermont", "county=York"}, false, ""},
		{"two state filters", []string{"state=Maine,Vermont", "state=Ohio,Utah"}, false, ""},
		{"states with row", []string{"state=Maine,Vermont"}, true, ""},
	} {
		var ff filterFlags
		for _, f := range c.filters {
			if err := ff.Set(f); err != nil {
				t.Fatal(err)
			}
		}
		got := ""
		if param, value, ok := repeaterBookAreaList(ff, c.row); ok {
			got = param + "=" + value
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// An area list must reach the request, without the parameters it replaces.
func TestQueryRepeaterBookSendsAreaList(t *testing.T) {
	old := repeaterBookHttpClient
	t.Cleanup(func() { repeaterBookHttpClient = old })
	var query url.Values
	repeaterBookHttpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		query = r.URL.Query()
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{},
			Body: io.NopCloser(strings.NewReader(`{"count":2,"results":[
				{"State":"Oregon","Use":"OPEN","Operational Status":"On-air"},
				{"State":"Idaho","Use":"OPEN","Operational Status":"On-air"}]}`)),
			Request: r,
		}, nil
	})}
	var ff filterFlags
	ff.Set("state=Oregon,Washington")
	ff.Set("mode=analog")
	res, err := QueryRepeaterBook(ff)
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{"state_ids": {"41,53"}, "mode": {"analog"}}
	if !reflect.DeepEqual(query, want) {
		t.Errorf("query = %v, want %v", query, want)
	}
	if res.Count != 1 {
		t.Errorf("got %d results, want 1 after local filtering", res.Count)
	}
}

// Rest-of-world results contain country codes, but users filter by name.
func TestQueryRepeaterBookFiltersCountriesByName(t *testing.T) {
	oldClient, oldRow := repeaterBookHttpClient, rowRepeaterBookDB
	t.Cleanup(func() { repeaterBookHttpClient, rowRepeaterBookDB = oldClient, oldRow })
	rowRepeaterBookDB = true
	repeaterBookHttpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{},
			Body: io.NopCloser(strings.NewReader(`{"count":3,"results":[
				{"Country":"LU","Use":"OPEN","Operational Status":"On-air"},
				{"Country":"LI","Use":"OPEN","Operational Status":"On-air"},
				{"Country":"DE","Use":"OPEN","Operational Status":"On-air"}]}`)),
			Request: r,
		}, nil
	})}
	for _, f := range []string{"country=Luxembourg,Liechtenstein", "country=LU,LI"} {
		var ff filterFlags
		if err := ff.Set(f); err != nil {
			t.Fatal(err)
		}
		res, err := QueryRepeaterBook(ff)
		if err != nil {
			t.Fatal(err)
		}
		if res.Count != 2 {
			t.Errorf("%s: got %d results, want 2", f, res.Count)
		}
	}
}
