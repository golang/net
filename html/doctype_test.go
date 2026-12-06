// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package html

import (
	"strings"
	"testing"
)

func TestDoctypeQuirks(t *testing.T) {
	tests := []struct {
		doctype string
		quirks  bool
	}{
		{`<!DOCTYPE html>`, false},
		{`<!DOCTYPE html >`, false},
		{`<!DOCTYPE>`, true},
		{`<!DOCTYPE htm>`, true},
		{`<!DOCTYPE html foo>`, true},
		{`<!DOCTYPE html foobar>`, true},

		// The system identifier is optional after a public identifier (go.dev/issue/83784).
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01//EN">`, false},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01//EN" >`, false},
		{`<!DOCTYPE html PUBLIC 'abc'>`, false},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">`, false},
		{`<!DOCTYPE html PUBLIC "abc""xyz">`, false},
		{`<!DOCTYPE html SYSTEM "about:legacy-compat">`, false},

		// Missing or malformed identifiers set force-quirks.
		{`<!DOCTYPE html PUBLIC>`, true},
		{`<!DOCTYPE html PUBLIC >`, true},
		{`<!DOCTYPE html PUBLIC abc>`, true},
		{`<!DOCTYPE html PUBLIC "abc>`, true},
		{`<!DOCTYPE html PUBLIC "abc" xyz>`, true},
		{`<!DOCTYPE html PUBLIC "abc" "xyz>`, true},
		{`<!DOCTYPE html SYSTEM>`, true},
		{`<!DOCTYPE html SYSTEM abc>`, true},
		{`<!DOCTYPE html SYSTEM "abc>`, true},

		// Public identifiers that always set quirks mode.
		{`<!DOCTYPE html PUBLIC "-//W3O//DTD W3 HTML Strict 3.0//EN//">`, true},
		{`<!DOCTYPE html PUBLIC "-/W3C/DTD HTML 4.0 Transitional/EN">`, true},
		{`<!DOCTYPE html PUBLIC "-/W3C/DTD HTML 4.0 Transitional/EN" "xyz">`, true},
		{`<!DOCTYPE html PUBLIC "HTML">`, true},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">`, true},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.0 Transitional//EN" "http://www.w3.org/TR/REC-html40/loose.dtd">`, true},
		{`<!DOCTYPE html SYSTEM "http://www.ibm.com/data/dtd/v11/ibmxhtml1-transitional.dtd">`, true},

		// Public identifiers that set quirks mode only without a system identifier.
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN">`, true},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01 Frameset//EN">`, true},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">`, false},
		{`<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01 Frameset//EN" "http://www.w3.org/TR/html4/frameset.dtd">`, false},
	}
	for _, test := range tests {
		z := NewTokenizer(strings.NewReader(test.doctype))
		if tt := z.Next(); tt != DoctypeToken {
			t.Errorf("%s: got %v token, want Doctype", test.doctype, tt)
			continue
		}
		if _, quirks := parseDoctype(string(z.Text())); quirks != test.quirks {
			t.Errorf("%s: got quirks %v, want %v", test.doctype, quirks, test.quirks)
		}
	}
}
