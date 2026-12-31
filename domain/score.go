package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ScoreSignal is one rule that contributes to a lead's score.
type ScoreSignal struct {
	Label  string
	Points int32
	Met    bool
}

const minMessageLength = 20

// ScoreSignals evaluates every scoring rule for l. The points of all rules add
// up to 100, so the score reads as a percentage and every point is explained.
func ScoreSignals(l Lead) []ScoreSignal {
	return []ScoreSignal{
		{"Work email address", 25, isWorkEmail(l.Email)},
		{"Decision-maker title", 20, isDecisionMaker(l.Title)},
		{"Company known", 15, l.Company != ""},
		{"Came to you", 15, l.Source == SourceForm || l.Source == SourceReferral},
		{"Phone number", 10, l.Phone != ""},
		{"Wrote a real message", 10, utf8.RuneCountInString(l.Message) >= minMessageLength},
		{"Website known", 5, l.Website != ""},
	}
}

// ScoreLead sums the points of the rules that l meets, from 0 to 100.
func ScoreLead(l Lead) int32 {
	var score int32
	for _, s := range ScoreSignals(l) {
		if s.Met {
			score += s.Points
		}
	}
	return score
}

var freeEmailDomains = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "yahoo.com": true, "ymail.com": true,
	"hotmail.com": true, "outlook.com": true, "live.com": true, "msn.com": true,
	"icloud.com": true, "me.com": true, "mac.com": true, "aol.com": true,
	"proton.me": true, "protonmail.com": true, "gmx.com": true, "gmx.net": true,
	"mail.com": true, "yandex.com": true, "zoho.com": true, "qq.com": true, "163.com": true,
}

func isWorkEmail(email string) bool {
	_, host, ok := strings.Cut(email, "@")
	return ok && !freeEmailDomains[strings.ToLower(host)]
}

var decisionWords = map[string]bool{
	"ceo": true, "cto": true, "cfo": true, "coo": true, "cmo": true, "cio": true, "cpo": true, "cro": true,
	"chief": true, "founder": true, "cofounder": true, "owner": true, "president": true,
	"partner": true, "director": true, "head": true, "vp": true, "svp": true, "evp": true, "principal": true,
}

// isDecisionMaker matches whole words, so "Headhunter" is not a "head".
func isDecisionMaker(title string) bool {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	for _, w := range words {
		if decisionWords[w] {
			return true
		}
	}
	return false
}
