package main

// Which Kindle this is, from the model code in its serial number (/proc/usid), the way
// KOReader does it (frontend/device/kindle/device.lua; codes from the MobileRead wiki's
// Kindle Serial Numbers page). Older serials start with B or 9 and carry the code in
// characters 3–4; newer ones in characters 4–6.
//
// The model gives the screen's size (portrait pixels) when FBInk can't tell (newer
// firmware), and whether Compact suits it.

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type kindleModel struct {
	Name    string
	W, H    int  // the panel, portrait; 0 when not known
	Compact bool // Compact on by default (6" Basic Kindles)
	NoTouch bool // no touchscreen: Desk Buddy can't be used
}

var (
	small    = func(n string) kindleModel { return kindleModel{Name: n, W: 600, H: 800, Compact: true} }
	keyboard = func(n string) kindleModel { return kindleModel{Name: n, W: 600, H: 800, NoTouch: true} }
	pw       = func(n string) kindleModel { return kindleModel{Name: n, W: 758, H: 1024} }
	hd       = func(n string) kindleModel { return kindleModel{Name: n, W: 1072, H: 1448} }
	basicHD  = func(n string) kindleModel { return kindleModel{Name: n, W: 1072, H: 1448, Compact: true} }
	big      = func(n string) kindleModel { return kindleModel{Name: n, W: 1236, H: 1648} }
	bigger   = func(n string) kindleModel { return kindleModel{Name: n, W: 1264, H: 1680} }
	scribe   = func(n string) kindleModel { return kindleModel{Name: n, W: 1860, H: 2480} }
)

// older serials (B… / 9…): characters 3–4
var modelsV1 = map[string]kindleModel{}

// newer serials: characters 4–6
var modelsV2 = map[string]kindleModel{}

func init() {
	add := func(m map[string]kindleModel, k kindleModel, codes string) {
		for _, c := range strings.Fields(codes) {
			m[c] = k
		}
	}
	add(modelsV1, keyboard("Kindle 2"), "02 03")
	add(modelsV1, kindleModel{Name: "Kindle DX", W: 824, H: 1200, NoTouch: true}, "04 05 09")
	add(modelsV1, keyboard("Kindle Keyboard"), "08 06 0A")
	add(modelsV1, keyboard("Kindle 4"), "0E 23")
	add(modelsV1, small("Kindle Touch"), "0F 11 10 12")
	add(modelsV1, pw("Paperwhite 1"), "24 1B 1D 1F 1C 20")
	add(modelsV1, pw("Paperwhite 2"), "D4 5A D5 D6 D7 D8 F2 17 60 F4 F9 62 61 5F")
	add(modelsV1, small("Kindle Basic (2014)"), "C6 DD")
	add(modelsV1, hd("Voyage"), "13 54 2A 4F 52 53")

	add(modelsV2, hd("Paperwhite 3"), "0G1 0G2 0G4 0G5 0G6 0G7 0KB 0KC 0KD 0KE 0KF 0KG 0LK 0LL")
	add(modelsV2, hd("Oasis"), "0GC 0GD 0GR 0GS 0GT 0GU")
	add(modelsV2, bigger("Oasis 2"), "0LM 0LN 0LP 0LQ 0P1 0P2 0P6 0P7 0P8 0S1 0S2 0S3 0S4 0S7 0SA")
	add(modelsV2, small("Kindle Basic (2016)"), "0DU 0K9 0KA")
	add(modelsV2, hd("Paperwhite 4"), "0PP 0T1 0T2 0T3 0T4 0T5 0T6 0T7 0TJ 0TK 0TL 0TM 0TN 102 103 16Q 16R 16S 16T 16U 16V")
	add(modelsV2, small("Kindle Basic (2019)"), "10L 0WF 0WG 0WH 0WJ 0VB")
	add(modelsV2, bigger("Oasis 3"), "11L 0WQ 0WP 0WN 0WM 0WL")
	add(modelsV2, big("Paperwhite 5"), "1Q0 1PX 1VD 21A 2BJ 2DK")
	add(modelsV2, big("Paperwhite Signature Edition"), "1LG 219 2BH")
	add(modelsV2, basicHD("Kindle Basic (2022)"), "22D 25T 23A 2AQ 2AP 1XH 22C")
	add(modelsV2, scribe("Scribe"), "27J 2BL 263 227 2BM 23L 23M 270 3V0 3V1 3X5 3UV 3X4 3X3 41E 410")
	add(modelsV2, bigger("Colorsoft"), "3H2 3H4 3H6 3H7 3H9 3JT 3J6 455 456 4EP 34X 3HB 5R6 5R7 5R8 5R9 5RA 5RB 65R 65S 65T")
	add(modelsV2, basicHD("Kindle Basic (2024)"), "A89 3L2 3L3 3L4 3L5 3L6 3KM")
	add(modelsV2, bigger("Paperwhite (2024)"), "33W 33X 346 349 3H3 3H5 3H8 3HA 3J5 3JS")
	add(modelsV2, kindleModel{Name: "Scribe (2025)"}, "4PG 4PE 4PL 4F8 4FA 454")
	add(modelsV2, kindleModel{Name: "Scribe Colorsoft"}, "4VX 4PF 4PH 4F9 4FB 46P")
}

// modelFromSerial: the model for a serial number; ok is false when it isn't in the list.
func modelFromSerial(sn string) (kindleModel, bool) {
	sn = strings.ToUpper(strings.TrimSpace(sn))
	if len(sn) < 6 {
		return kindleModel{}, false
	}
	if sn[0] == 'B' || sn[0] == '9' {
		m, ok := modelsV1[sn[2:4]]
		return m, ok
	}
	m, ok := modelsV2[sn[3:6]]
	return m, ok
}

// thisKindle: this Kindle's model, read once ("" Name when not known).
var thisKindle = func() kindleModel {
	b, err := os.ReadFile("/proc/usid")
	if err != nil {
		modelWhy = "no serial: " + err.Error()
		return kindleModel{}
	}
	m, ok := modelFromSerial(string(b))
	if !ok {
		code := strings.TrimSpace(string(b))
		modelWhy = fmt.Sprintf("code %q", code[:min(6, len(code))]) // the model part only, not the whole serial
		log.Printf("unknown Kindle model %s", modelWhy)
	}
	return m
}()

// modelWhy: why the model isn't known, for the info report.
var modelWhy string

// or: s, or else when s is empty.
func or(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}
