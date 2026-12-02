package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"
)

func TestIntegrationAcceptance(t *testing.T) {
	for _, tc := range []struct {
		name    string
		actions []string
		extra   []event
		pass    bool
	}{{"both pass", []string{"pass", "pass"}, nil, true}, {"skip", []string{"skip", "pass"}, nil, false}, {"failed", []string{"fail", "pass"}, nil, false}, {"compilation only", nil, nil, false}, {"one absent", []string{"pass"}, nil, false}, {"other skip", []string{"pass", "pass"}, []event{{Package: acceptancePackage, Test: "Other", Action: "skip"}}, false}, {"package failure", []string{"pass", "pass"}, []event{{Package: acceptancePackage, Action: "fail"}}, false}} {
		t.Run(tc.name, func(t *testing.T) {
			var input, out, summary bytes.Buffer
			enc := json.NewEncoder(&input)
			for i, a := range tc.actions {
				enc.Encode(event{Action: a, Package: acceptancePackage, Test: required[i]})
			}
			enc.Encode(event{Action: "pass", Package: acceptancePackage})
			for _, e := range tc.extra {
				enc.Encode(e)
			}
			e := report(&input, &out, &summary, "integration")
			if (e == nil) != tc.pass {
				t.Fatalf("%v\n%s", e, summary.String())
			}
			var doc document
			if e := xml.Unmarshal(out.Bytes(), &doc); e != nil {
				t.Fatal(e)
			}
			if !tc.pass && doc.Suite.Failures == 0 && doc.Suite.Skipped == 0 {
				t.Fatal("missing JUnit failure evidence")
			}
			if tc.name == "compilation only" && doc.Suite.Failures != 2 {
				t.Fatal(doc.Suite)
			}
		})
	}
}
func TestUnitXMLAndDiagnostics(t *testing.T) {
	var input, out, summary bytes.Buffer
	input.WriteString("go: downloading dependency\nmalformed\n")
	enc := json.NewEncoder(&input)
	enc.Encode(event{Action: "skip", Package: "p<&", Test: "Test<name>", Elapsed: 0.25})
	enc.Encode(event{Action: "pass", Package: "p<&"})
	if e := report(&input, &out, &summary, "unit"); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "&lt;") {
		t.Fatal(out.String())
	}
	var doc document
	if e := xml.Unmarshal(out.Bytes(), &doc); e != nil {
		t.Fatal(e)
	}
	if doc.Suite.Tests != 1 || doc.Suite.Skipped != 1 || doc.Suite.Cases[0].Class != "p<&" || doc.Suite.Cases[0].Time != "0.25" {
		t.Fatal(doc)
	}
}
func TestEmptyAndPackageFailureFailClosed(t *testing.T) {
	for _, in := range []string{"", `{"Action":"pass","Package":"p"}`, "{\"Action\":\"fail\",\"Package\":\"p\"}\n{\"Action\":\"pass\",\"Package\":\"p\",\"Test\":\"TestX\"}"} {
		if e := report(strings.NewReader(in), &bytes.Buffer{}, &bytes.Buffer{}, "race"); e == nil {
			t.Fatal("accepted", in)
		}
	}
}
