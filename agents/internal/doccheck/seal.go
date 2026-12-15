package doccheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Seal adds the SHA-256 of the archived record at p, a repo-relative path,
// to the manifest under root, creating the manifest when it's absent. It
// refuses, leaving the manifest unchanged, when p is already sealed or isn't
// a regular file with an archived record's path and header, so no command
// ever rewrites an entry.
func Seal(root, p string) error {
	p = filepath.ToSlash(p)
	if m := recordPath.FindStringSubmatch(p); m == nil || m[1] != "archived" {
		return fmt.Errorf("%s: not an archived record; its path must be docs/decisions/archived/<class>/YYYY-MM-DD-kebab-slug.md", p)
	}
	file := filepath.Join(root, filepath.FromSlash(manifestPath))
	var sealed map[string]string
	data, err := os.ReadFile(file)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &sealed); err != nil {
			return fmt.Errorf("%s: %w", manifestPath, err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if _, ok := sealed[p]; ok {
		return fmt.Errorf("%s: already sealed; archived records are frozen", p)
	}

	full := filepath.Join(root, filepath.FromSlash(p))
	info, err := os.Lstat(full)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: not a regular file", p)
	}
	content, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	if bad := headerFindings(p, "archived", splitLines(content)); len(bad) > 0 {
		var msgs []string
		for _, f := range bad {
			msgs = append(msgs, f.Message)
		}
		return fmt.Errorf("%s: %s", p, strings.Join(msgs, "; "))
	}

	if sealed == nil {
		sealed = map[string]string{}
	}
	sealed[p] = digest(content)
	out, err := json.MarshalIndent(sealed, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, append(out, '\n'), 0o644)
}
