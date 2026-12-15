package wiki

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// insideRoot reports whether target resolves to a path inside root, without
// following a symlink whose target leaves root.
func insideRoot(root, target string) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, resolved)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// bundleFiles lists the files a content root contributes to the site, the page
// walk and the archive, as paths relative to the root and in sorted order. One
// list keeps a file that serves the same file that downloads.
//
// Dotfiles and dot-directories are skipped: a bundle directory is a real working
// tree as often as not, and nothing in a wiki should publish a .git directory or
// a .env.
//
// The root is resolved first, because WalkDir treats a symlinked starting point
// as a file; a bundle reached through a link would otherwise yield nothing.
func bundleFiles(root string) (string, []string, error) {
	real, err := resolveRoot(root)
	if err != nil {
		return "", nil, err
	}
	var files []string
	err = filepath.WalkDir(real, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(real, p)
		if relErr != nil {
			return relErr
		}
		if rel == "." {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil
			}
			inside, err := filepath.Rel(real, target)
			if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
				return nil
			}
			info, err := os.Stat(target)
			if err != nil || info.IsDir() || !info.Mode().IsRegular() {
				return nil
			}
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	sort.Strings(files)
	return real, files, nil
}
