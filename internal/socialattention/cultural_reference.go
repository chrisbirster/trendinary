package socialattention

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Generic engagement vocabulary alone is not a topic. It may still
// occur inside a phrase with a distinctive reference.
var genericReferenceWords = map[string]bool{
	"viral":true,"trending":true,"trend":true,"video":true,"videos":true,
	"watch":true,"share":true,"follow":true,"subscribe":true,"amazing":true,
	"awesome":true,"great":true,"good":true,"best":true,"latest":true,
	"content":true,"creator":true,"creators":true,"everyone":true,
	"challenge":true,"dance":true,"sound":true,"remix":true,"meme":true,
	"memes":true,"news":true,"update":true,"check":true,"love":true,
	"funny":true,"cool":true,"nice":true,"wow":true,"clip":true,
}

func specificWords(words []string) bool {
	for _, word := range words {
		if meaningfulWord(word) && !genericReferenceWords[word] {
			return true
		}
	}
	return false
}

// splitReferenceTag retains explicit word boundaries only. Never guess
// segmentation of an all-lowercase hashtag or expand an unknown acronym.
func splitReferenceTag(tag string) []string {
	var b strings.Builder
	var prev rune
	for _, r := range tag {
		if r == '_' {
			b.WriteByte(' ')
		} else {
			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
		}
		prev = r
	}
	return tokenize(b.String())
}

func addReference(out []string, words []string) []string {
	if len(words)<2 || len(words)>5 || !specificWords(words) {
		return out
	}
	meaningful:=0
	for _, word:=range words {
		if meaningfulWord(word) { meaningful++ }
	}
	// A short token such as OK can be part of a distinct explicit reference.
	if meaningful<1 {return out}
	return appendUnique(out,strings.Join(words," "),MaxPhrases)
}

// culturalPhrases gives explicit references priority, then retains the
// existing bounded n-gram fallback. Sentence and URL boundaries must
// not manufacture phrases across unrelated clauses.
func culturalPhrases(text string) []string {
	out:=make([]string,0,MaxPhrases)
	// Explicit quotes are bounded by input size and the shared phrase cap.
	var quote rune
	start:=0
	for i,r:=range text {
		if quote!=0 {
			if r==quote || (quote=='“' && r=='”') {
				out=addReference(out,tokenize(text[start:i]))
				quote=0
			}
		} else if r=='"' || r=='“' {
			quote=r
			start=i+utf8.RuneLen(r)
		}
		if len(out)==MaxPhrases {return out}
	}
	// Preserve original case until segmentation; raw hashtag keys are
	// still emitted separately by Extract.
	for _, field:=range strings.Fields(text) {
		field=strings.TrimLeft(field,"([{\"“")
		if !strings.HasPrefix(field,"#") {continue}
		tag:=strings.TrimPrefix(field,"#")
		end:=0
		for i,r:=range tag {
			if !isHashtagRune(r) {break}
			end=i+utf8.RuneLen(r)
		}
		if end==0 || end>MaxTokenBytes {continue}
		tag=tag[:end]
		if _,ignored:=ignoredHashtags[strings.ToLower(tag)];ignored {continue}
		out=addReference(out,splitReferenceTag(tag))
		if len(out)==MaxPhrases {return out}
	}
	// Prefer phrases ending in a textual cultural cue. This is a hint,
	// not proof of a dance, sound, meme or participation event.
	segments:=strings.FieldsFunc(text,func(r rune)bool{
		return r=='.'||r=='!'||r=='?'||r==';'||r=='\n'||r=='\r'||r=='。'||r=='！'||r=='？'
	})
	for _,segment:=range segments {
		words:=tokenize(segment)
		for i,w:=range words {
			switch w {
			case "dance","challenge","meme","sound","remix","craze","sharing":
				if i>0 {
					start:=i-1
					if i>1 && meaningfulWord(words[i-2]) {start=i-2}
					out=addReference(out,words[start:i+1])
				}
			}
			if len(out)==MaxPhrases {return out}
		}
	}
	for _,segment:=range segments {
		for _,phrase:=range extractPhrases(segment) {
			out=appendUnique(out,phrase,MaxPhrases)
			if len(out)==MaxPhrases {return out}
		}
	}
	return out
}
