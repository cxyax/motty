package sessionimport

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestXterminalSSHExportReadsPasswordAuthOnly(t *testing.T) {
	lines := []string{
		`# SSH list → Copy to clipboard`,
		`host=dev.example.test port=2222 user=root authType=password password="  test=$#\"\\尾  " title="Dev Server" note="test note"`,
		`host=key.example.test username=deploy auth=privateKey pass=not-a-login-password privateKey="/not/read" passphrase=not-imported`,
		`host=id.example.test authType=identity identityId=ref password=not-imported`,
		`host=ask.example.test authType=askEveryTime password=not-imported`,
		`protocol=SSH host=other.example.test pass='second test'`,
		`protocol=rdp host=desk.example.test authType=password password=not-imported`,
		`host=routed.example.test authType=password jumpServerIds="[1]" password=not-imported`,
	}
	path := write(t, t.TempDir(), "ssh.txt", []byte(bom+strings.Join(lines, "\r\n")))
	result, err := Parse(XterminalExport, []string{path})
	if err != nil || len(result.Entries) != 5 || result.Keys != 1 || result.Skipped != 2 || result.PlainSecrets != 5 {
		t.Fatalf("entries=%d keys=%d skipped=%d plaintext=%d err=%v", len(result.Entries), result.Keys, result.Skipped, result.PlainSecrets, err)
	}
	first := result.Entries[0]
	if first.Name != "Dev Server" || first.User != "root" || first.Host != "dev.example.test" || first.Port != 2222 || first.Password != `  test=$#"\尾  ` {
		t.Fatal("the SSH record or its quoted password changed")
	}
	for _, entry := range result.Entries[1:4] {
		if entry.Password != "" || entry.SSHSettings != nil {
			t.Fatal("a key or non-password credential became a login password or key reference")
		}
	}
	if last := result.Entries[4]; last.Port != 22 || last.Password != "second test" {
		t.Fatal("missing default SSH port or explicit SSH password")
	}
}

func TestXterminalSSHExportRejectsAmbiguousRowsWithoutLeakingThem(t *testing.T) {
	const sensitive = "fixture-never-display"
	invalid := []string{
		`host=a.test authType=password password="` + sensitive,
		`host=a.test authType=password password="` + sensitive + `"trailing`,
		`host=a.test authType=password password=x pass=` + sensitive,
		`host=a.test port=` + sensitive + ` authType=password`,
		`host=a.test password=` + sensitive, // no SSH protocol or auth marker
	}
	path := write(t, t.TempDir(), "mixed.txt", []byte(strings.Join(append(invalid, `host=b.test authType=password password=ok`), "\n")))
	result, err := Parse(XterminalExport, []string{path})
	if err != nil || len(result.Entries) != 1 || result.Entries[0].Host != "b.test" || len(result.Warnings) == 0 || result.Skipped != 1 {
		t.Fatal("malformed or non-SSH records were not skipped independently")
	}
	if strings.Contains(strings.Join(result.Warnings, "\n"), sensitive) {
		t.Fatal("a malformed record appeared in a diagnostic")
	}
	for _, bad := range []string{invalid[0], "SQLite format 3\x00" + sensitive, "\xff" + sensitive} {
		if result, err := ParseXterminalText(bad); err == nil || strings.Contains(err.Error()+strings.Join(result.Warnings, " "), sensitive) {
			t.Fatal("bad pasted text was accepted or leaked into a diagnostic")
		}
		file := write(t, t.TempDir(), "bad.txt", []byte(bad))
		if _, err := Parse(XterminalExport, []string{file}); err == nil || strings.Contains(err.Error(), sensitive) {
			t.Fatal("bad export accepted or its contents included in the error")
		}
	}
}

func TestXterminalGroupIDsNeedRepositoryPaths(t *testing.T) {
	const line = "host=demo.test groupId=leaf authType=askEveryTime"
	file := write(t, t.TempDir(), "ssh.txt", []byte(line))
	for _, read := range []func() (Result, error){
		func() (Result, error) { return ParseXterminalText(line) },
		func() (Result, error) { return Parse(XterminalExport, []string{file}) },
	} {
		result, err := read()
		if err != nil || len(result.Entries) != 1 || result.Entries[0].Group != "" || result.Entries[0].XterminalGroupID != "leaf" {
			t.Fatal("the group reference was lost or used as a folder name")
		}
	}
	// Only SSH group records are present; looking up a name does not need
	// any server or credential records. IDs have no owner in the text.
	path := xtermStore(t, filepath.Join(t.TempDir(), "sqlite", "local-store.db"), []struct{ key, payload string }{
		{"u-" + xtermGroupStoreSuffix, `{"_id":"root","name":"客户"}`},
		{"u-" + xtermGroupStoreSuffix, `{"_id":"leaf","name":"Production","parentId":"root"}`},
		{"v-" + xtermGroupStoreSuffix, `{"_id":"root","name":"Other account"}`},
		{"u-" + xtermGroupStoreSuffix, `{"_id":"orphan","name":"Lost","parentId":"gone"}`},
		{"v-GeneralDatabaseLocalImp-rdp", `{"_id":"rdp","name":"not an SSH group"}`},
	})
	paths, err := XterminalGroupPaths(filepath.Dir(path))
	if err != nil || paths["leaf"] != "客户/Production" || paths["root"] != "" || paths["orphan"] != "" || paths["rdp"] != "" {
		t.Fatal("missing hierarchy or guessed an ambiguous/non-SSH group")
	}
}

func TestXterminalPasteEnforcesByteLimit(t *testing.T) {
	row := "host=dev.example.test authType=askEveryTime\r\n"
	input := bom + row + "#" + strings.Repeat("x", MaxFileSize-len(bom+row)-1)
	if result, err := ParseXterminalText(input); err != nil || len(result.Entries) != 1 {
		t.Fatal("rejected an in-limit UTF-8 paste with BOM and CRLF")
	}
	if _, err := ParseXterminalText(input + "x"); !errors.Is(err, ErrXterminalTextTooLarge) {
		t.Fatal("did not reject a paste one byte over the limit")
	}
}

func TestXterminalSSHExportHonorsEntryLimit(t *testing.T) {
	row := "host=dev.example.test user=dev authType=password password=test\n"
	path := write(t, t.TempDir(), "many.txt", []byte(strings.Repeat(row, MaxEntries+1)))
	result, err := Parse(XterminalExport, []string{path})
	if err != nil || len(result.Entries) != MaxEntries || result.PlainSecrets != MaxEntries || len(result.Warnings) == 0 {
		t.Fatal("entry limit not enforced or not reported")
	}
}
