// Command testreport converts native Go JSON test events to JUnit and enforces
// real PostgreSQL acceptance outcomes for integration runs.
package main

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type event struct {
	Action, Package, Test string
	Elapsed               float64
}
type key struct{ Package, Test string }
type outcome struct {
	Action  string
	Elapsed float64
}
type message struct {
	Text string `xml:",chardata"`
}
type testCase struct {
	Class   string   `xml:"classname,attr"`
	Name    string   `xml:"name,attr"`
	Time    string   `xml:"time,attr,omitempty"`
	Failure *message `xml:"failure,omitempty"`
	Skipped *message `xml:"skipped,omitempty"`
}
type suite struct {
	Name     string     `xml:"name,attr"`
	Tests    int        `xml:"tests,attr"`
	Failures int        `xml:"failures,attr"`
	Skipped  int        `xml:"skipped,attr"`
	Cases    []testCase `xml:"testcase"`
}
type document struct {
	XMLName xml.Name `xml:"testsuites"`
	Suite   suite    `xml:"testsuite"`
}

const acceptancePackage = "github.com/gomnium/skeleton/tests"

var required = []string{"TestPhase2PostgresAuthRBACAndCRUD", "TestPostgresPersistenceMigrationsAndHTTP"}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: testreport EVENTS JUNIT {unit|race|integration}")
		os.Exit(2)
	}
	in, e := os.Open(os.Args[1])
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	defer in.Close()
	var b strings.Builder
	e = report(in, &b, os.Stdout, os.Args[3])
	if writeErr := os.WriteFile(os.Args[2], []byte(b.String()), 0644); writeErr != nil {
		fmt.Fprintln(os.Stderr, writeErr)
		os.Exit(1)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func report(in io.Reader, out, summary io.Writer, mode string) error {
	if mode != "unit" && mode != "race" && mode != "integration" {
		return errors.New("unknown report mode")
	}
	states := map[key]outcome{}
	packages := map[string]string{}
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 4096), 16*1024*1024)
	for scan.Scan() {
		var e event
		if json.Unmarshal(scan.Bytes(), &e) != nil {
			continue
		}
		if e.Package == "" {
			continue
		}
		switch e.Action {
		case "pass", "fail", "skip":
			if e.Test != "" {
				states[key{e.Package, e.Test}] = outcome{e.Action, e.Elapsed}
			} else {
				packages[e.Package] = e.Action
			}
		}
	}
	if e := scan.Err(); e != nil {
		return e
	}
	doc := document{Suite: suite{Name: mode}}
	keys := make([]key, 0, len(states))
	for k := range states {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Package != keys[j].Package {
			return keys[i].Package < keys[j].Package
		}
		return keys[i].Test < keys[j].Test
	})
	for _, k := range keys {
		v := states[k]
		c := testCase{Class: k.Package, Name: k.Test, Time: strconv.FormatFloat(v.Elapsed, 'f', -1, 64)}
		switch v.Action {
		case "fail":
			c.Failure = &message{"See JSON test artifact for details."}
		case "skip":
			c.Skipped = &message{"See JSON test artifact for details."}
		}
		doc.Suite.Cases = append(doc.Suite.Cases, c)
	}
	names := make([]string, 0, len(packages))
	for p := range packages {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		if packages[p] == "fail" {
			doc.Suite.Cases = append(doc.Suite.Cases, testCase{Class: p, Name: "package", Failure: &message{"Package failed; see raw artifact."}})
		}
	}
	missing := []string{}
	if mode == "integration" {
		for _, name := range required {
			if states[key{acceptancePackage, name}].Action != "pass" {
				missing = append(missing, name)
				doc.Suite.Cases = append(doc.Suite.Cases, testCase{Class: acceptancePackage, Name: name + " (required acceptance)", Failure: &message{"Required PostgreSQL scenario did not pass (absent, skipped or failed)."}})
			}
		}
	}
	for _, c := range doc.Suite.Cases {
		doc.Suite.Tests++
		if c.Failure != nil {
			doc.Suite.Failures++
		}
		if c.Skipped != nil {
			doc.Suite.Skipped++
		}
	}
	if _, e := io.WriteString(out, xml.Header); e != nil {
		return e
	}
	enc := xml.NewEncoder(out)
	enc.Indent("", "  ")
	if e := enc.Encode(doc); e != nil {
		return e
	}
	fmt.Fprintf(summary, "%s: %d test outcomes, %d failures, %d skips, %d packages\n", mode, len(states), doc.Suite.Failures, doc.Suite.Skipped, len(packages))
	if len(missing) > 0 {
		return fmt.Errorf("required PostgreSQL passes missing: %s", strings.Join(missing, ", "))
	}
	if doc.Suite.Failures > 0 || len(packages) == 0 || len(states) == 0 || (mode == "integration" && doc.Suite.Skipped > 0) {
		return errors.New("test outcomes did not satisfy acceptance")
	}
	return nil
}
