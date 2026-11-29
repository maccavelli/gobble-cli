package catalog

import "testing"

// A models.json whose providers object is empty is no file: nil, with no
// diagnostic and no error, so every reader treats it as none; a file whose
// providers are all skipped keeps today's result and its diagnostic
// (0079-MADR J4a).
func TestParseModelsJSONEmpty_0079(t *testing.T) {
	for name, doc := range map[string]string{
		"bare":                  `{"providers": {}}`,
		"comment_and_comma":     "// c\n{\"providers\": {},}",
		"comment_inside_object": "{\n  // none yet\n  \"providers\": {\n  }\n}\n",
	} {
		mj, diags, err := ParseModelsJSON([]byte(doc), "", ProviderIDs())
		if mj != nil || diags != nil || err != nil {
			t.Errorf("%s: %v, %q, %v; want nil, nil, nil", name, mj, diags, err)
		}
	}
	mj, diags, err := ParseModelsJSON([]byte(`{"providers": {"x": {}}}`), "", ProviderIDs())
	if mj == nil || len(diags) != 1 || err != nil {
		t.Errorf("all skipped: %v, %q, %v; want a result and one diagnostic", mj, diags, err)
	}
}
