package main

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const modernCodeplug = `version: 0.15.1
settings: {}
radioIDs:
  - dmr: {id: id1, name: N0CALL, number: 1234567}
  - m17: {id: id2, name: M17, call: N0CALL}
contacts:
  - dmr: {id: cont1, name: Local, ring: false, type: GroupCall, number: 9}
  - dtmf: {id: cont2, name: Star, ring: false, number: "*12A#"}
  - dtmf: {id: cont3, name: Zeros, ring: false, number: 0123}
  - m17: {id: cont4, name: Everyone, broadcast: true}
groupLists: []
channels:
  - fm: {id: ch1, name: Zulu, rxFrequency: 146.52 MHz, txFrequency: 146.52 MHz, timeout: 3 min, vox: off}
  - am: {id: ch2, name: Yankee, rxFrequency: 121.5 MHz}
  - dmr: {id: ch3, name: Xray, rxFrequency: 441 MHz, txFrequency: 446 MHz, timeout: !default "", radioId: !default "", radioFoundry: {mode: P25}}
  - m17: {id: ch7, name: Whiskey, rxFrequency: 442 MHz, txFrequency: 447 MHz, accessNumber: 3}
zones:
  - {id: zone1, name: All, A: [ch1, ch2, ch3, ch7], B: []}
commercial:
  encryptionKeys: []
`

func parseCodeplug(t *testing.T, text string) Codeplug {
	t.Helper()
	var c Codeplug
	if err := yaml.Unmarshal([]byte(text), &c); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return c
}

func marshalCodeplug(t *testing.T, c Codeplug) string {
	t.Helper()
	b, err := yaml.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	return string(b)
}

func TestModernCodeplugRoundTrip(t *testing.T) {
	out := marshalCodeplug(t, parseCodeplug(t, modernCodeplug))
	var want, got map[string]interface{}
	if err := yaml.Unmarshal([]byte(modernCodeplug), &want); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("codeplug changed in round trip\nwant %v\ngot  %v", want, got)
	}
	// Compare the text too: decoding hides !default tags and leading zeros
	for _, text := range []string{"number: 0123", `timeout: !default ""`, `radioId: !default ""`} {
		if !strings.Contains(out, text) {
			t.Errorf("output lost %q:\n%s", text, out)
		}
	}
}

func TestModernCodeplugIDsAndNames(t *testing.T) {
	c := parseCodeplug(t, modernCodeplug)
	for _, want := range []string{"ch8", "ch9"} {
		id := NewID(ToSliceOfIDer(c.Channels), "ch")
		if id != want {
			t.Errorf("new channel ID = %q, want %q", id, want)
		}
		c.Channels = append(c.Channels, &Channel{Analog: Analog{ID: id}})
	}
	if id := NewID(ToSliceOfIDer(c.Contacts), "cont"); id != "cont5" {
		t.Errorf("new contact ID = %q, want cont5", id)
	}
	for id, want := range map[string]string{"ch1": "Zulu", "ch2": "Yankee", "ch3": "Xray", "ch7": "Whiskey", "ch99": ""} {
		if got := getChannelName(id, c); got != want {
			t.Errorf("getChannelName(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestNewIDDefaultPrefix(t *testing.T) {
	if id := NewID([]IDer{Zone{ID: "home"}}, "zone"); id != "zone1" {
		t.Errorf("NewID = %q, want zone1", id)
	}
}

func TestOldChannelNamesWrittenAsNew(t *testing.T) {
	c := parseCodeplug(t, `version: 0.12.0
channels:
  - analog: {id: ch1, name: FM, squelch: !default "", extra: 1}
  - digital: {id: ch2, name: DMR, colorCode: 3, timeout: !default "", roaming: !default ""}
`)
	c.Channels = append(c.Channels, &Channel{Analog: Analog{ID: "ch3"}}, &Channel{Digital: Digital{ID: "ch4"}})
	out := marshalCodeplug(t, c)

	var got struct {
		Channels []map[string]map[string]interface{}
	}
	if err := yaml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	want := []struct{ key, id string }{{"fm", "ch1"}, {"dmr", "ch2"}, {"fm", "ch3"}, {"dmr", "ch4"}}
	if len(got.Channels) != len(want) {
		t.Fatalf("got %d channels, want %d:\n%s", len(got.Channels), len(want), out)
	}
	for i, w := range want {
		// QDMR rejects a channel with more than one key
		if ch := got.Channels[i]; len(ch) != 1 || ch[w.key]["id"] != w.id {
			t.Errorf("channel %d = %v, want only %q with ID %s", i, ch, w.key, w.id)
		}
	}
	if !strings.Contains(out, `roaming: !default ""`) {
		t.Errorf("roaming lost its !default tag:\n%s", out)
	}
	if got.Channels[0]["fm"]["extra"] != 1 || got.Channels[1]["dmr"]["colorCode"] != 3 {
		t.Errorf("channel fields lost:\n%s", out)
	}
}

func TestChannelWithoutIDKept(t *testing.T) {
	out := marshalCodeplug(t, parseCodeplug(t, "channels:\n  - analog: {name: No ID}\n"))
	if !strings.Contains(out, "name: No ID") {
		t.Errorf("channel lost:\n%s", out)
	}
}
