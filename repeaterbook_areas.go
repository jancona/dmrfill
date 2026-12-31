package main

import "strings"

// RepeaterBook accepts at most this many areas in one request
const repeaterBookMaxAreas = 5

// repeaterBookAreaList looks for a filter naming several states (or, for the
// rest-of-world database, several countries) that RepeaterBook can answer in
// one request. It returns the query parameter to send, or ok == false if the
// filters can't be expressed that way.
//
// See https://www.repeaterbook.com/wiki/doku.php?id=api#multiple_areas_in_one_export
func repeaterBookAreaList(filters filterFlags, row bool) (param, value string, ok bool) {
	areaKey, param, areaIDs := "state", "state_ids", repeaterBookStateIDs
	if row {
		areaKey, param, areaIDs = "country", "countries", repeaterBookCountryCodes
	}
	var areas []string
	for _, f := range filters {
		if f.key == areaKey && len(f.value) > 1 {
			if areas != nil {
				return "", "", false
			}
			areas = f.value
			continue
		}
		// Area lists can only be combined with mode and frequency
		_, isParam := repeaterBookQueryParamNames[f.key]
		if isParam && len(f.value) == 1 && f.key != "mode" && f.key != "frequency" {
			return "", "", false
		}
	}

	var ids []string
	seen := map[string]bool{}
	for _, a := range areas {
		id, known := areaIDs[a]
		if row && !known && isCountryCode(a) {
			id, known = a, true
		}
		if !known {
			return "", "", false
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 || len(ids) > repeaterBookMaxAreas {
		return "", "", false
	}
	return param, strings.Join(ids, ","), true
}

// addCountryCodes lets country filters given by name match rest-of-world
// results, which contain country codes ("LU") rather than names.
func addCountryCodes(filters filterFlags) filterFlags {
	var result filterFlags
	for _, f := range filters {
		if f.key == "country" {
			values := append([]string{}, f.value...)
			for _, v := range f.value {
				if code, ok := repeaterBookCountryCodes[v]; ok {
					values = append(values, code)
				}
			}
			f.value = values
		}
		result = append(result, f)
	}
	return result
}

func isCountryCode(s string) bool {
	for _, code := range repeaterBookCountryCodes {
		if code == s {
			return true
		}
	}
	return false
}

// IDs from https://www.repeaterbook.com/api/geography.json

// US, Canada and Mexico
var repeaterBookStateIDs = map[string]string{
	"Alabama":                   "01",
	"Alaska":                    "02",
	"American Samoa":            "AS",
	"Arizona":                   "04",
	"Arkansas":                  "05",
	"California":                "06",
	"Colorado":                  "08",
	"Connecticut":               "09",
	"Delaware":                  "10",
	"District of Columbia":      "11",
	"Florida":                   "12",
	"Georgia":                   "13",
	"Guam":                      "66",
	"Hawaii":                    "15",
	"Idaho":                     "16",
	"Illinois":                  "17",
	"Indiana":                   "18",
	"Iowa":                      "19",
	"Kansas":                    "20",
	"Kentucky":                  "21",
	"Louisiana":                 "22",
	"Maine":                     "23",
	"Maryland":                  "24",
	"Massachusetts":             "25",
	"Michigan":                  "26",
	"Minnesota":                 "27",
	"Mississippi":               "28",
	"Missouri":                  "29",
	"Montana":                   "30",
	"Nebraska":                  "31",
	"Nevada":                    "32",
	"New Hampshire":             "33",
	"New Jersey":                "34",
	"New Mexico":                "35",
	"New York":                  "36",
	"North Carolina":            "37",
	"North Dakota":              "38",
	"Ohio":                      "39",
	"Oklahoma":                  "40",
	"Oregon":                    "41",
	"Pennsylvania":              "42",
	"Puerto Rico":               "72",
	"Rhode Island":              "44",
	"South Carolina":            "45",
	"South Dakota":              "46",
	"Tennessee":                 "47",
	"Texas":                     "48",
	"Utah":                      "49",
	"Vermont":                   "50",
	"Virgin Islands":            "78",
	"Virginia":                  "51",
	"Washington":                "53",
	"West Virginia":             "54",
	"Wisconsin":                 "55",
	"Wyoming":                   "56",
	"Alberta":                   "CA01",
	"British Columbia":          "CA02",
	"Manitoba":                  "CA03",
	"New Brunswick":             "CA04",
	"Newfoundland":              "CA05",
	"Newfoundland and Labrador": "CA05",
	"Northwest Territories":     "CA13",
	"Nova Scotia":               "CA07",
	"Nunavut":                   "CA14",
	"Ontario":                   "CA08",
	"Prince Edward Island":      "CA09",
	"Quebec":                    "CA10",
	"Saskatchewan":              "CA11",
	"Yukon":                     "CA12",
	"Yukon Territory":           "CA12",
	"Aguascalientes":            "MX01",
	"Baja California":           "MX02",
	"Baja California Sur":       "MX03",
	"Campeche":                  "MX04",
	"Chiapas":                   "MX05",
	"Chihuahua":                 "MX06",
	"Coahuila":                  "MX07",
	"Colima":                    "MX08",
	"Durango":                   "MX10",
	"Guanajuato":                "MX11",
	"Guerrero":                  "MX12",
	"Hidalgo":                   "MX13",
	"Jalisco":                   "MX14",
	"Mexico":                    "MX15",
	"Mexico City":               "MX09",
	"Michoacán":                 "MX16",
	"Morelos":                   "MX17",
	"Nayarit":                   "MX18",
	"Nuevo Leon":                "MX19",
	"Oaxaca":                    "MX20",
	"Puebla":                    "MX21",
	"Queretaro":                 "MX22",
	"Quintana Roo":              "MX23",
	"San Luis Potosi":           "MX24",
	"Sinaloa":                   "MX25",
	"Sonora":                    "MX26",
	"Tabasco":                   "MX27",
	"Tamaulipas":                "MX28",
	"Tlaxcala":                  "MX29",
	"Veracruz":                  "MX30",
	"Yucatan":                   "MX31",
	"Zacatecas":                 "MX32",
}

// Rest of world
var repeaterBookCountryCodes = map[string]string{
	"Afghanistan":                      "AF",
	"Albania":                          "AL",
	"Andorra":                          "AD",
	"Anguilla":                         "AI",
	"Antigua and Barbuda":              "AG",
	"Argentina":                        "AR",
	"Armenia":                          "AM",
	"Aruba":                            "AW",
	"Australia":                        "AU",
	"Austria":                          "AT",
	"Azerbaijan":                       "AZ",
	"Bahamas":                          "BS",
	"Bangladesh":                       "BD",
	"Barbados":                         "BB",
	"Belarus":                          "BY",
	"Belgium":                          "BE",
	"Belize":                           "BZ",
	"Bolivarian Republic of Venezuela": "VE",
	"Bosnia and Herzegovina":           "BA",
	"Brazil":                           "BR",
	"Bulgaria":                         "BG",
	"Cape Verde":                       "CV",
	"Caribbean Netherlands":            "BQ",
	"Cayman Islands":                   "KY",
	"Chile":                            "CL",
	"China":                            "CN",
	"Colombia":                         "CO",
	"Costa Rica":                       "CR",
	"Croatia":                          "HR",
	"Curaçao":                          "CW",
	"Cyprus":                           "CY",
	"Czech Republic":                   "CZ",
	"Denmark":                          "DK",
	"Dominica":                         "DM",
	"Dominican Republic":               "DO",
	"Ecuador":                          "EC",
	"El Salvador":                      "SV",
	"Estonia":                          "EE",
	"Faroe Islands":                    "FO",
	"Finland":                          "FI",
	"France":                           "FR",
	"Georgia":                          "GE",
	"Germany":                          "DE",
	"Gibraltar":                        "GI",
	"Greece":                           "GR",
	"Grenada":                          "GD",
	"Guatemala":                        "GT",
	"Guernsey":                         "GG",
	"Guyana":                           "GY",
	"Haiti":                            "HT",
	"Honduras":                         "HN",
	"Hungary":                          "HU",
	"Iceland":                          "IS",
	"India":                            "IN",
	"Indonesia":                        "ID",
	"Ireland":                          "IE",
	"Isle of Man":                      "IM",
	"Israel":                           "IL",
	"Italy":                            "IT",
	"Jamaica":                          "JM",
	"Japan":                            "JP",
	"Jersey":                           "JE",
	"Jordan":                           "JO",
	"Kenya":                            "KE",
	"Kosovo":                           "XK",
	"Kuwait":                           "KW",
	"Lao People's Democratic Republic": "LA",
	"Latvia":                           "LV",
	"Liechtenstein":                    "LI",
	"Lithuania":                        "LT",
	"Luxembourg":                       "LU",
	"Malaysia":                         "MY",
	"Malta":                            "MT",
	"Moldova":                          "MD",
	"Montserrat":                       "MS",
	"Morocco":                          "MA",
	"Namibia":                          "NA",
	"Nepal":                            "NP",
	"Netherlands":                      "NL",
	"New Zealand":                      "NZ",
	"Nicaragua":                        "NI",
	"Norway":                           "NO",
	"Oman":                             "OM",
	"Pakistan":                         "PK",
	"Panama":                           "PA",
	"Paraguay":                         "PY",
	"Peru":                             "PE",
	"Philippines":                      "PH",
	"Plurinational State of Bolivia":   "BO",
	"Poland":                           "PL",
	"Portugal":                         "PT",
	"Republic of Korea":                "KR",
	"Republic of North Macedonia":      "MK",
	"Romania":                          "RO",
	"Russian Federation":               "RU",
	"Saint Kitts and Nevis":            "KN",
	"Saint Lucia":                      "LC",
	"Saint Vincent and the Grenadines": "VC",
	"San Marino":                       "SM",
	"Serbia":                           "RS",
	"Singapore":                        "SG",
	"Sint Maarten (Dutch part)":        "SX",
	"Slovakia":                         "SK",
	"Slovenia":                         "SI",
	"South Africa":                     "ZA",
	"Spain":                            "ES",
	"Sri Lanka":                        "LK",
	"Suriname":                         "SR",
	"Sweden":                           "SE",
	"Switzerland":                      "CH",
	"Taiwan":                           "TW",
	"Thailand":                         "TH",
	"Trinidad and Tobago":              "TT",
	"Turkey":                           "TR",
	"Ukraine":                          "UA",
	"United Arab Emirates":             "AE",
	"United Kingdom":                   "GB",
	"Uruguay":                          "UY",
}
