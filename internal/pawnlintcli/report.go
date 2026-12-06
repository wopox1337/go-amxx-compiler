package pawnlintcli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

func printable(s string) string {
	var out strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029' {
			quoted := strconv.QuoteRuneToASCII(r)
			out.WriteString(quoted[1 : len(quoted)-1])
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func report(out io.Writer, format string, files []pawnlint.File, findings []pawnlint.Finding) error {
	switch format {
	case "json":
		return json.NewEncoder(out).Encode(findings)
	case "sarif":
		return json.NewEncoder(out).Encode(makeSARIF(files, findings))
	default:
		for _, f := range findings {
			if _, err := fmt.Fprintf(out, "%s:%d:%d: %s %s: %s\n", printable(f.Path), f.Start.Line, f.Start.Column,
				f.Severity, f.Rule, printable(f.Message)); err != nil {
				return err
			}
		}
		return nil
	}
}

type sarif struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool struct {
		Driver struct {
			Name           string      `json:"name"`
			InformationURI string      `json:"informationUri"`
			Rules          []sarifRule `json:"rules,omitempty"`
		} `json:"driver"`
	} `json:"tool"`
	ColumnKind string        `json:"columnKind"`
	Results    []sarifResult `json:"results"`
}

type sarifRule struct {
	ID pawnlint.RuleID `json:"id"`
}

type sarifResult struct {
	RuleID    pawnlint.RuleID `json:"ruleId"`
	RuleIndex int             `json:"ruleIndex"`
	Level     string          `json:"level"`
	Message   struct {
		Text string `json:"text"`
	} `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifLocation struct {
	Physical struct {
		Artifact struct {
			URI string `json:"uri"`
		} `json:"artifactLocation"`
		Region struct {
			StartLine   int `json:"startLine"`
			StartColumn int `json:"startColumn"`
			EndLine     int `json:"endLine"`
			EndColumn   int `json:"endColumn"`
		} `json:"region"`
	} `json:"physicalLocation"`
}

func makeSARIF(files []pawnlint.File, findings []pawnlint.Finding) sarif {
	filenameSource := make(map[string][]byte, len(files))
	for _, file := range files {
		filenameSource[file.Path] = file.Source
	}
	index := map[pawnlint.RuleID]int{}
	var ids []pawnlint.RuleID
	for _, finding := range findings {
		if _, ok := index[finding.Rule]; !ok {
			ids = append(ids, finding.Rule)
			index[finding.Rule] = 0
		}
	}
	slices.Sort(ids)
	run := sarifRun{ColumnKind: "unicodeCodePoints", Results: make([]sarifResult, 0, len(findings))}
	run.Tool.Driver.Name = "pawnlint"
	run.Tool.Driver.InformationURI = "https://github.com/wopox1337/go-amxx-compiler"
	for i, id := range ids {
		index[id] = i
		run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, sarifRule{ID: id})
	}
	column := func(src []byte, p pawnlint.Position) int {
		return utf8.RuneCount(src[p.Offset-p.Column+1:p.Offset]) + 1
	}
	for _, finding := range findings {
		location := sarifLocation{}
		uri := url.URL{Path: finding.Path}
		location.Physical.Artifact.URI = uri.String()
		r := &location.Physical.Region
		src := filenameSource[finding.Path]
		r.StartLine, r.EndLine = finding.Start.Line, finding.End.Line
		r.StartColumn, r.EndColumn = column(src, finding.Start), column(src, finding.End)
		level := string(finding.Severity)
		if finding.Severity == pawnlint.Info {
			level = "note"
		}
		result := sarifResult{
			RuleID: finding.Rule, RuleIndex: index[finding.Rule], Level: level,
			Locations: []sarifLocation{location},
		}
		result.Message.Text = finding.Message
		run.Results = append(run.Results, result)
	}
	return sarif{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs:    []sarifRun{run},
	}
}
