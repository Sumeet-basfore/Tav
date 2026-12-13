package router

import (
	"strings"
	"testing"
)

var registered = []string{"files.search", "text.extract", "text.summarize"}

func TestRouteExplicit(t *testing.T) {
	dec, err := RouteExplicit("text.summarize", registered)
	if err != nil || dec.Capability != "text.summarize" {
		t.Fatalf("got %+v, %v", dec, err)
	}
	_, err = RouteExplicit("text.classify", registered)
	if err == nil {
		t.Fatal("unknown capability must be a usage error")
	}
	if !strings.Contains(err.Error(), "text.extract") {
		t.Fatalf("error should list registered capabilities: %v", err)
	}
}

func TestNLMapsVerbsToCapabilities(t *testing.T) {
	cases := map[string]string{
		"summarize the quarterly notes":            "text.summarize",
		"condense this paragraph":                  "text.summarize",
		"extract the total and vendor from this":   "text.extract",
		"search for invoice in the notes folder":   "files.search",
		"grep for TODO in src":                     "files.search",
	}
	for task, want := range cases {
		dec := RouteNL(task, registered)
		if dec.Escalated || dec.Capability != want {
			t.Errorf("RouteNL(%q) = %+v, want %s", task, dec, want)
		}
	}
}

// R-REG-01: a task with no matching capability verb escalates, never misroutes.
func TestRREG01NoFitTaskEscalates(t *testing.T) {
	for _, task := range []string{
		"classify this ticket as billing or login",
		"what is the capital of France",
		"Fix it.",
	} {
		dec := RouteNL(task, registered)
		if !dec.Escalated {
			t.Errorf("R-REG-01: %q escalated=false (%+v), want escalation", task, dec)
		}
	}
}

// R-REG-02: mixed tasks with unsupported elements escalate; Tav never performs
// only part of a task.
func TestRREG02MixedTaskEscalates(t *testing.T) {
	for _, task := range []string{
		"compute 12 * 12 then summarize this file",
		"convert 10 km to miles and extract the total",
		"summarize the log and email it to the team",
	} {
		dec := RouteNL(task, registered)
		if !dec.Escalated {
			t.Errorf("R-REG-02: %q routed to %q, want escalation", task, dec.Capability)
		}
	}
	// A pure summarize task must still route.
	if dec := RouteNL("summarize this file", registered); dec.Escalated {
		t.Errorf("pure summarize task escalated: %+v", dec)
	}
}

// R-REG-03: capability nouns in filler do not route; the verb decides.
func TestRREG03FillerNounsDoNotRoute(t *testing.T) {
	if dec := RouteNL("the invoice was delayed again, as usual", registered); !dec.Escalated {
		t.Errorf("filler noun routed to %q, want escalation", dec.Capability)
	}
	// The same noun with a real verb routes by verb.
	if dec := RouteNL("search for invoice in the notes folder", registered); dec.Escalated || dec.Capability != "files.search" {
		t.Errorf("verb-led search misrouted: %+v", dec)
	}
}

// R-REG-04: date/version tokens never influence routing; no math path exists.
func TestRREG04DatesNeverInfluenceRouting(t *testing.T) {
	dec := RouteNL("summarize the log from 2026-02-11 and 03/09/26", registered)
	if dec.Escalated || dec.Capability != "text.summarize" {
		t.Errorf("date-laden summarize misrouted: %+v", dec)
	}
	if dec := RouteNL("03/09/26 12/25/26 v1.2.3-rc1", registered); !dec.Escalated {
		t.Errorf("bare dates routed to %q, want escalation", dec.Capability)
	}
}

// A4: the router can only ever name a registered capability.
func TestNLBoundedToRegistered(t *testing.T) {
	only := []string{"text.summarize"}
	for _, task := range []string{
		"search for x", "extract the fields", "summarize this",
		"compute 1+1 then delete files",
	} {
		dec := RouteNL(task, only)
		if !dec.Escalated && dec.Capability != "text.summarize" {
			t.Errorf("task %q escaped the registered set: %+v", task, dec)
		}
	}
}
