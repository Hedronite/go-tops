package mutate

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Hedronite/go-tops/internal/gate"
	"github.com/Hedronite/go-tops/internal/gobuild"
)

// Shard is one part of a tier 2 run split across jobs (§6.4). It holds what
// became of each mutant of its files and no verdict.
type Shard struct {
	Head    string        `json:"head"`
	Index   int           `json:"shard"`
	Count   int           `json:"of"`
	Build   gobuild.Build `json:"build"`
	Files   []string      `json:"files"`
	Mutants []FileOutcome `json:"mutants"`
}

// ShardDir is where a shard writes its result, under the module root.
const ShardDir = ".go-tops"

// ShardFile is the name of shard i of n's result.
func ShardFile(i, n int) string { return fmt.Sprintf("mutation-shard-%d-of-%d.json", i, n) }

var shardFileRE = regexp.MustCompile(`^mutation-shard-\d+-of-\d+\.json$`)

// PlannedCounts is the number of mutants of each file, counted from the source
// without running any: the same for every build.
func PlannedCounts(dir string, files []string) (map[string]int, error) {
	enabled := EnabledMutators()
	out := make(map[string]int, len(files))
	for _, rel := range files {
		src, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		lines := map[int]bool{}
		for i := range bytes.Count(src, []byte("\n")) + 1 {
			lines[i+1] = true
		}
		if out[rel], err = CountMutantsOnLines(src, lines, enabled); err != nil {
			return nil, fmt.Errorf("count mutants in %s: %w", rel, err)
		}
	}
	return out, nil
}

// piece is what goes to one shard as a whole: a package, or one file of a
// package over the share.
type piece struct {
	path  string
	count int
	files []string
}

// Assign cuts the files into n shards, a function of the planned counts and n
// alone (§6.4). The share of a shard is the total divided by n, rounded up. A
// package whose count is over the share is split into its files; every other
// package stays whole. The pieces are taken largest first, ties by path, and
// each goes to the shard with the smallest count so far, ties to the first.
func Assign(planned map[string]int, n int) [][]string {
	shards := make([][]string, n)
	load := make([]int, n)
	for _, p := range pieces(planned, n) {
		at := slices.Index(load, slices.Min(load))
		shards[at] = append(shards[at], p.files...)
		load[at] += p.count
	}
	for i := range shards {
		slices.Sort(shards[i])
	}
	return shards
}

// pieces are the packages and the split-off files, in the order they are dealt.
func pieces(planned map[string]int, n int) []piece {
	total := 0
	packages := map[string]*piece{}
	for _, file := range sortedFiles(planned) {
		dir := path.Dir(file)
		if packages[dir] == nil {
			packages[dir] = &piece{path: dir}
		}
		packages[dir].count += planned[file]
		packages[dir].files = append(packages[dir].files, file)
		total += planned[file]
	}
	share := (total + n - 1) / n
	var out []piece
	for _, p := range packages {
		if p.count <= share {
			out = append(out, *p)
			continue
		}
		for _, file := range p.files {
			out = append(out, piece{path: file, count: planned[file], files: []string{file}})
		}
	}
	slices.SortFunc(out, func(a, b piece) int {
		return cmp.Or(cmp.Compare(b.count, a.count), strings.Compare(a.path, b.path))
	})
	return out
}

func sortedFiles[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for file := range m {
		out = append(out, file)
	}
	slices.Sort(out)
	return out
}

// RunShard runs the tier 2 mutation over shard i of n.
func RunShard(ctx context.Context, env gate.Env, build gobuild.Build, i, n int, opts OverlayOptions) (Shard, error) {
	if i < 1 || i > n {
		return Shard{}, fmt.Errorf("there is no shard %d of %d", i, n)
	}
	whole, err := WholeModule(ctx, env.Exec, env.Dir, build)
	if err != nil {
		return Shard{}, err
	}
	planned, err := PlannedCounts(env.Dir, sortedFiles(whole.ProductionFiles))
	if err != nil {
		return Shard{}, err
	}
	files := Assign(planned, n)[i-1]
	scope := whole
	scope.InBuildFiles = map[string]map[int]bool{}
	for _, file := range files {
		if lines, ok := whole.InBuildFiles[file]; ok {
			scope.InBuildFiles[file] = lines
		}
	}
	mutants, err := Outcomes(ctx, env, scope, build, opts)
	if err != nil {
		return Shard{}, err
	}
	return Shard{Head: whole.BaseSHA, Index: i, Count: n, Build: build, Files: append([]string{}, files...), Mutants: mutants}, nil
}

// Write saves the shard's result under the module root and returns its path
// relative to it.
func (s Shard) Write(dir string) (string, error) {
	rel := path.Join(ShardDir, ShardFile(s.Index, s.Count))
	data, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(dir, ShardDir), 0o755); err != nil {
		return "", err
	}
	return rel, os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), append(data, '\n'), 0o644)
}

// ReadShards reads every shard result under root, however deep: an artifact
// download may give each shard a directory of its own.
func ReadShards(root string) ([]Shard, error) {
	var out []Shard
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !shardFileRE.MatchString(d.Name()) {
			return err
		}
		s, err := readShard(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		out = append(out, s)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no shard result under %s", root)
	}
	slices.SortFunc(out, func(a, b Shard) int { return cmp.Compare(a.Index, b.Index) })
	return out, nil
}

func readShard(p string) (Shard, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return Shard{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s Shard
	if err := dec.Decode(&s); err != nil {
		return Shard{}, fmt.Errorf("not a shard result: %w", err)
	}
	if want := ShardFile(s.Index, s.Count); filepath.Base(p) != want {
		return Shard{}, errors.New("the file name does not match its contents, " + want)
	}
	return s, nil
}

// Merge joins the shards of one run into its outcomes. It fails when a shard is
// missing or doubled, a shard was run at another HEAD or under another build, a
// production file is in two shards or in none, or a file's mutants are not all
// there: no mutant is sampled.
func Merge(dir string, shards []Shard, whole DiffResult, build gobuild.Build) ([]FileOutcome, error) {
	if err := sameRun(shards, whole.BaseSHA, build); err != nil {
		return nil, err
	}
	owner, err := partition(shards, whole.ProductionFiles)
	if err != nil {
		return nil, err
	}
	planned, err := PlannedCounts(dir, sortedFiles(whole.ProductionFiles))
	if err != nil {
		return nil, err
	}
	var out []FileOutcome
	got := map[string]int{}
	for _, s := range shards {
		for _, m := range s.Mutants {
			if owner[m.File] != s.Index {
				return nil, fmt.Errorf("shard %d holds a mutant of %s, which is not one of its files", s.Index, m.File)
			}
			got[m.File]++
			out = append(out, m)
		}
	}
	return out, complete(planned, got, whole.InBuildFiles)
}

// sameRun checks that the shards are all n shards of one run of this tree.
func sameRun(shards []Shard, head string, build gobuild.Build) error {
	if len(shards) == 0 {
		return errors.New("no shard result")
	}
	n := shards[0].Count
	seen := map[int]bool{}
	for _, s := range shards {
		if err := s.partOf(n, head, build); err != nil {
			return err
		}
		if seen[s.Index] {
			return fmt.Errorf("shard %d of %d is doubled or out of range", s.Index, n)
		}
		seen[s.Index] = true
	}
	for i := 1; i <= n; i++ {
		if !seen[i] {
			return errors.New("shard " + strconv.Itoa(i) + " of " + strconv.Itoa(n) + " is missing")
		}
	}
	return nil
}

// partOf checks that one shard is a shard of a run of n shards of this tree.
func (s Shard) partOf(n int, head string, build gobuild.Build) error {
	switch {
	case s.Count != n:
		return fmt.Errorf("shards of two runs: one of %d and one of %d", n, s.Count)
	case s.Index < 1 || s.Index > n:
		return fmt.Errorf("shard %d of %d is doubled or out of range", s.Index, n)
	case s.Head != head:
		return fmt.Errorf("shard %d was run at %s, not at HEAD %s", s.Index, s.Head, head)
	case !s.Build.Equal(build):
		return fmt.Errorf("shard %d was run under another build than this run's", s.Index)
	}
	return nil
}

// partition checks that the shards' files are the production files, each once,
// and returns each file's shard.
func partition(shards []Shard, files map[string]map[int]bool) (map[string]int, error) {
	owner := map[string]int{}
	for _, s := range shards {
		for _, file := range s.Files {
			if _, ok := files[file]; !ok {
				return nil, fmt.Errorf("shard %d holds %s, which is no production file of this tree", s.Index, file)
			}
			if other, ok := owner[file]; ok {
				return nil, fmt.Errorf("%s is in shard %d and shard %d", file, other, s.Index)
			}
			owner[file] = s.Index
		}
	}
	for _, file := range sortedFiles(files) {
		if _, ok := owner[file]; !ok {
			return nil, fmt.Errorf("%s is in no shard", file)
		}
	}
	return owner, nil
}

// complete checks that every file the build compiles has an outcome for each of
// its planned mutants, and a file it does not compile has none.
func complete(planned, got map[string]int, inBuild map[string]map[int]bool) error {
	for _, file := range sortedFiles(planned) {
		want := 0
		if _, ok := inBuild[file]; ok {
			want = planned[file]
		}
		if got[file] != want {
			return fmt.Errorf("%s has %d mutant outcomes, want %d", file, got[file], want)
		}
	}
	return nil
}
