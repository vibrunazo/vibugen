package cns

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

const (
	IMax = int32(^uint32(0) >> 1)
	IErr = ^IMax
)

func Min[T int | int32 | int64 | float32 | float64](args ...T) (min T) {
	for i, x := range args {
		if i == 0 || x < min {
			min = x
		}
	}
	return
}

func Max[T int | int32 | int64 | float32 | float64](args ...T) (max T) {
	for i, x := range args {
		if i == 0 || x > max {
			max = x
		}
	}
	return
}

func Abs[T int | int32 | int64 | float32 | float64](val T) (res T) {
	if val < 0 {
		return -val
	}
	return val
}

func Pow(x, y float32) float32 {
	return float32(math.Pow(float64(x), float64(y)))
}

func IsNumeric(s string) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil
}

func Atoi(str string) int32 {
	var n int64
	str = strings.TrimSpace(str)
	if len(str) > 0 {
		var a string
		if str[0] == '-' || str[0] == '+' {
			a = str[1:]
		} else {
			a = str
		}
		for i := range a {
			if a[i] < '0' || '9' < a[i] {
				break
			}
			n = n*10 + int64(a[i]-'0')
			if n > 2147483647 {
				sys.appendToConsole(fmt.Sprintf("WARNING: Atoi conversion outside int32 range: %v", a[:i+1]))
				LogMessage("Atoi conversion outside int32 range: %v", a[:i+1])
				if str[0] == '-' {
					return IErr
				}
				return IMax
			}
		}
		if str[0] == '-' {
			n *= -1
		}
	}
	return int32(n)
}

func Atof(str string) float64 {
	f := 0.0
	str = strings.TrimSpace(str)
	if len(str) > 0 {
		var a string
		if str[0] == '-' || str[0] == '+' {
			a = str[1:]
		} else {
			a = str
		}
		i, p := 0, 0
		for ; i < len(a); i++ {
			if a[i] == '.' {
				if p != 0 {
					break
				}
				p = i + 1
				continue
			}
			if a[i] < '0' || '9' < a[i] {
				break
			}
			f = f*10 + float64(a[i]-'0')
		}
		e := 0.0
		if i+1 < len(a) && (a[i] == 'e' || a[i] == 'E') {
			j := i + 1
			if a[j] == '-' || a[j] == '+' {
				j++
			}
			for ; j < len(a) && '0' <= a[j] && a[j] <= '9'; j++ {
				e = e*10 + float64(a[j]-'0')
			}
			if e != 0 {
				if str[i+1] == '-' {
					e *= -1
				}
				if p == 0 {
					p = i
				}
			}
		}
		if p > 0 {
			f *= math.Pow10(p - i + int(e))
		}
		if str[0] == '-' {
			f *= -1
		}
	}
	return f
}

func readDigit(d string) (int32, bool) {
	if len(d) == 0 || (len(d) >= 2 && d[0] == '0') {
		return 0, false
	}
	for _, c := range d {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	return int32(Atof(d)), true
}

func Btoi(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

func LoadText(filename string) (string, error) {
	rc, err := OpenFile(filename)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	bytes, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	if len(bytes) >= 3 && bytes[0] == 0xef && bytes[1] == 0xbb && bytes[2] == 0xbf { // UTF-8 BOM
		return string(bytes[3:]), nil
	}

	return string(bytes), nil
}

func decodeShiftJIS(input string) string {
	bytes := []byte(input)

	if utf8.Valid(bytes) {
		return input
	}

	decodedBytes, _, err := transform.Bytes(japanese.ShiftJIS.NewDecoder(), bytes)
	if err != nil {
		LogMessage("Warning: Failed to decode string as Shift_JIS, falling back to original. String: %s, Error: %v", input, err)
		return input
	}
	return string(decodedBytes)
}

func FileExist(filename string) string {
	filename = filepath.ToSlash(filename)
	isZip, zipFilePath, pathInZip := IsZipPath(filename)
	if isZip {
		var actualZipFilePathOnDisk string
		info, err := os.Stat(zipFilePath)
		if err == nil && !info.IsDir() {

			actualZipFilePathOnDisk = zipFilePath
		} else if os.IsNotExist(err) || (info != nil && info.IsDir()) {
			var pattern string
			tempPattern := ""
			for _, r := range zipFilePath {
				if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
					tempPattern += "[" + string(unicode.ToLower(r)) + string(unicode.ToUpper(r)) + "]"
				} else {
					tempPattern += string(r)
				}
			}
			pattern = tempPattern

			matches, _ := filepath.Glob(pattern)
			if len(matches) > 0 {
				// Ensure the found match is not a directory
				infoMatch, errMatch := os.Stat(matches[0])
				if errMatch == nil && !infoMatch.IsDir() {
					actualZipFilePathOnDisk = matches[0]
				} else {
					return ""
				}
			} else {
				return "" // Zip file not found by direct stat or glob
			}
		} else if err != nil {
			return "" // Some other error stating the zip file
		}
		// At this point, actualZipFilePathOnDisk should be the correct path to the zip file.
		// Now check if pathInZip is empty (meaning we only check for the zip file itself)
		if pathInZip == "" {
			return filepath.ToSlash(actualZipFilePathOnDisk)
		}

		// If pathInZip is specified, check for its existence within the archive
		zr, err := zip.OpenReader(actualZipFilePathOnDisk)
		if err != nil {
			return "" // Cannot open zip
		}
		defer zr.Close()
		pathInZipLower := strings.ToLower(pathInZip)
		foundInZip := false
		for _, f := range zr.File {
			if strings.ToLower(filepath.ToSlash(f.Name)) == pathInZipLower {
				foundInZip = true
				break
			}
		}
		if foundInZip {
			// Return the logical path (original filename) if the file exists in the zip
			return filename
		}
		return "" // File not found in zip
	}
	if info, err := os.Stat(filename); !os.IsNotExist(err) {
		if info == nil || info.IsDir() {
			return ""
		}
		return filepath.ToSlash(filename)
	}
	var pattern string
	for _, r := range filename {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
			pattern += "[" + string(unicode.ToLower(r)) +
				string(unicode.ToLower(r)+'A'-'a') + "]"
		} else if r == '*' || r == '?' || r == '[' {
			pattern += "\\" + string(r)
		} else {
			pattern += string(r)
		}
	}
	if m, _ := filepath.Glob(pattern); len(m) > 0 {
		info, _ := os.Stat(m[0])
		if info != nil && !info.IsDir() {
			return filepath.ToSlash(m[0])
		}
	}
	return ""
}

// SearchFile searches for 'file' in 'dirs'.
// 'dirs' elements are lookup roots: directory paths or logical paths to files such as .def files.
// Optional defaultDirs are subdirectories checked under each root after direct lookup, e.g. "font/" or "sound/".
func SearchFile(file string, dirs []string, defaultDirs ...string) string {
	file = strings.TrimSpace(file)
	if sc := strings.Index(file, ";"); sc >= 0 {
		file = strings.TrimSpace(file[:sc])
	}
	file = strings.Replace(file, "\\", "/", -1)
	if file == "" {
		return ""
	}
	hasDirPrefix := func(file, dir string) bool {
		file = strings.ToLower(filepath.ToSlash(file))
		dir = strings.ToLower(filepath.ToSlash(dir))
		return strings.HasPrefix(file, dir)
	}
	cleanDefaultDir := func(dir string) string {
		dir = strings.TrimSpace(filepath.ToSlash(dir))
		dir = strings.TrimPrefix(dir, "./")
		if dir == "" {
			return ""
		}
		if !strings.HasSuffix(dir, "/") {
			dir += "/"
		}
		return dir
	}
	addUnique := func(ss []string, s string) []string {
		for _, v := range ss {
			if v == s {
				return ss
			}
		}
		return append(ss, s)
	}
	roots := dirs
	var defaults []string
	for _, dir := range defaultDirs {
		if dir = cleanDefaultDir(dir); dir != "" {
			defaults = addUnique(defaults, dir)
		}
	}
	if len(roots) == 0 {
		roots = []string{""}
	}
	seen := map[string]bool{}
	try := func(candidate string) string {
		candidate = filepath.ToSlash(candidate)
		key := strings.ToLower(candidate)
		if seen[key] {
			return ""
		}
		seen[key] = true
		return FileExist(candidate)
	}
	join := func(base, name string) string {
		return joinSearchPath(base, name)
	}
	rootBases := func(root string) []string {
		root = filepath.ToSlash(strings.TrimSpace(root))
		if root == "" {
			return []string{""}
		}
		if isZipCtx, zipFileCtx, pathInZipCtx := IsZipPath(root); isZipCtx {
			baseDirInZip := filepath.ToSlash(filepath.Dir(pathInZipCtx))
			if baseDirInZip == "." {
				baseDirInZip = ""
			}
			return []string{join(zipFileCtx, baseDirInZip)}
		}
		if strings.HasSuffix(root, "/") {
			return []string{strings.TrimSuffix(root, "/")}
		}
		base := filepath.ToSlash(filepath.Dir(root))
		if base == "." {
			base = ""
		}
		bases := []string{base}
		if filepath.Ext(root) == "" {
			bases = addUnique(bases, root)
		}
		return bases
	}
	if isZipFull, _, _ := IsZipPath(file); isZipFull {
		if found := try(file); found != "" {
			return found
		}
	}
	if filepath.IsAbs(file) {
		if found := try(file); found != "" {
			return found
		}
	}
	for _, root := range roots {
		for _, base := range rootBases(root) {
			if found := try(join(base, file)); found != "" {
				return found
			}
			for _, d := range defaults {
				if hasDirPrefix(file, d) {
					continue
				}
				if found := try(join(base, filepath.Join(d, file))); found != "" {
					return found
				}
			}
		}
	}
	if found := try(file); found != "" {
		return found
	}
	return file
}

func LoadFile(file *string, dirs []string, defaultDir string, load func(string) error) error {
	// Allow optional quotes around paths
	*file = strings.TrimSpace(*file)
	if len(*file) >= 2 {
		q := (*file)[0]
		if (q == '"' || q == '\'') && (*file)[len(*file)-1] == q {
			*file = (*file)[1 : len(*file)-1]
		}
	}
	fp := SearchFile(*file, dirs, defaultDir)
	if err := load(fp); err != nil {
		if len(dirs) > 0 {
			return Error(dirs[0] + ":\n" + fp + "\n" + err.Error())
		}
		return Error(fp + "\n" + err.Error())
	}
	*file = fp
	return nil
}

// Splits a file path into directory and filename
// Only used for non-critical operations such as error logging
func SplitPath(p string) (dir, file string) {
	// Replace backslashes with forward slashes
	p = strings.ReplaceAll(p, "\\", "/")
	// Split at last slash
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i+1], p[i+1:]
	}
	return "", p
}

// Split string on separator, and remove all
// leading and trailing white space from each line
func SplitAndTrim(str, sep string) (ss []string) {
	ss = strings.Split(str, sep)
	for i, s := range ss {
		ss[i] = strings.TrimSpace(s)
	}
	return
}

func SectionName(sec string) (string, string) {
	if len(sec) == 0 || sec[0] != '[' {
		return "", ""
	}
	sec = strings.TrimSpace(strings.SplitN(sec, ";", 2)[0])
	if sec[len(sec)-1] != ']' {
		return "", ""
	}
	sec = sec[1:strings.Index(sec, "]")]
	var name string
	i := strings.Index(sec, " ")
	if i >= 0 {
		name = sec[:i+1]
		sec = sec[i+1:]
	} else {
		name = sec
		sec = ""
	}
	return strings.ToLower(name), sec
}

func HasExtension(file, ext string) bool {
	match, _ := regexp.MatchString(ext, filepath.Ext(strings.ToLower(file)))
	return match
}

/*
func sliceInsertInt(array []int, value int, index int) []int {
	return append(array[:index], append([]int{value}, array[index:]...)...)
}

func sliceRemoveInt(array []int, index int) []int {
	return append(array[:index], array[index+1:]...)
}

func sliceMoveInt(array []int, srcIndex int, dstIndex int) []int {
	value := array[srcIndex]
	return sliceInsertInt(sliceRemoveInt(array, srcIndex), value, dstIndex)
}
*/

func ParseIkemenVersion(versionStr string) [3]uint16 {
	var ver [3]uint16
	parts := SplitAndTrim(versionStr, ".")
	for i, s := range parts {
		if i >= len(ver) {
			break
		}
		if v, err := strconv.ParseUint(s, 10, 16); err == nil {
			ver[i] = uint16(v)
		} else {
			break
		}
	}
	return ver
}

func ParseMugenVersion(versionStr string) [2]uint16 {
	var ver [2]uint16
	parts := SplitAndTrim(versionStr, ".")
	for i, s := range parts {
		if i >= len(ver) {
			break
		}
		if v, err := strconv.ParseUint(s, 10, 16); err == nil {
			ver[i] = uint16(v)
		} else {
			return [2]uint16{0, 5}
		}
	}
	// Normalize everything except Mugen 1.0 and 1.1 to WinMugen.
	if ver == [2]uint16{1, 0} || ver == [2]uint16{1, 1} {
		return ver
	}
	return [2]uint16{0, 5}
}

type Error string

func (e Error) Error() string {
	return string(e)
}

// Replaces sys.errLog print calls because those only worked on Windows if Ikemen was built with a paired terminal
func LogMessage(format string, a ...any) {
	//now := time.Now().Format("15:04:05")
	msg := fmt.Sprintf(format, a...)
	//fmt.Fprintf(os.Stderr, "[%s] %s\n", now, msg)
	fmt.Fprintf(os.Stderr, "%s\n", msg)
}

type IniSection map[string]string

func NewIniSection() IniSection {
	return IniSection(make(map[string]string))
}

func ReadIniSection(lines []string, i *int) (
	is IniSection, name string, subname string) {
	for ; *i < len(lines); (*i)++ {
		name, subname = SectionName(lines[*i])
		if len(name) > 0 {
			(*i)++
			break
		}
	}
	if len(name) == 0 {
		return
	}
	is = NewIniSection()
	is.Parse(lines, i)
	return
}

func (is IniSection) Parse(lines []string, i *int) {
	for ; *i < len(lines); (*i)++ {
		if len(lines[*i]) > 0 && lines[*i][0] == '[' {
			break
		}
		line := strings.TrimSpace(strings.SplitN(lines[*i], ";", 2)[0])
		ia := strings.IndexAny(line, "= \t")
		if ia > 0 {
			name := strings.ToLower(line[:ia])
			var data string
			ia = strings.Index(line, "=")
			if ia >= 0 {
				data = strings.TrimSpace(line[ia+1:])
			}
			_, ok := is[name]
			if !ok {
				is[name] = data
			}
		}
	}
}

func (is IniSection) LoadFile(name string, dirs []string, defaultDir string,
	load func(string) error) error {
	str := is[name]
	if len(str) == 0 {
		return nil
	}
	return LoadFile(&str, dirs, defaultDir, load)
}

func (is IniSection) ReadI32(name string, out ...*int32) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = Atoi(s)
		}
	}
	return true
}

func (is IniSection) ReadF32(name string, out ...*float32) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = float32(Atof(s))
		}
	}
	return true
}

func (is IniSection) ReadBool(name string, out ...*bool) bool {
	str := is[name]
	if len(str) == 0 {
		return false
	}
	for i, s := range strings.Split(str, ",") {
		if i >= len(out) {
			break
		}
		if s = strings.TrimSpace(s); len(s) > 0 {
			*out[i] = Atoi(s) != 0
		}
	}
	return true
}

func (is IniSection) getText(name string) (str string, ok bool, err error) {
	str, ok = is[name]
	if !ok {
		return
	}
	if len(str) >= 2 && str[0] == '"' && str[len(str)-1] == '"' {
		str = str[1 : len(str)-1]
	} else {
		err = Error("String not enclosed in \"")
	}
	return
}

// compareNatural compares two strings using natural order
func compareNatural(a, b string) bool {
	re := regexp.MustCompile(`^([a-zA-Z_]+)(\d*)$`)

	// Extract prefix and numeric parts for both strings
	aMatches := re.FindStringSubmatch(a)
	bMatches := re.FindStringSubmatch(b)

	// If regex doesn't match, print warning and place non-matching items at the end
	if aMatches == nil || bMatches == nil {
		fmt.Printf("Warning: Skipping comparison for non-matching keys: '%s' vs '%s'\n", a, b)
		return a < b // Default to lexicographic comparison to prevent panic
	}

	// Extract prefix and numeric part
	aPrefix, aNumStr := aMatches[1], aMatches[2]
	bPrefix, bNumStr := bMatches[1], bMatches[2]

	// Compare prefixes lexicographically
	if aPrefix != bPrefix {
		return aPrefix < bPrefix
	}

	// Parse numeric part (default to 0 if empty)
	return Atoi(aNumStr) < Atoi(bNumStr)
}

// SortedKeys returns the keys of the map sorted in natural order.
// It works with any map where the key is a string.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	// Sort using natural order
	sort.Slice(keys, func(i, j int) bool {
		return compareNatural(keys[i], keys[j])
	})

	return keys
}

func IsZipPath(path string) (isZip bool, zipFilePath string, pathInZip string) {
	path = filepath.ToSlash(path) // Normalize to forward slashes

	// Try to find ".zip/" as a separator.
	// This handles cases like "C:/path/to/archive.zip/internal/file.txt"
	// or "chars/archive.zip/internal/file.txt"
	idx := strings.Index(strings.ToLower(path), ".zip/")
	if idx != -1 {
		potentialZipPath := path[:idx+4]
		zipFilePath = potentialZipPath
		pathInZip = path[idx+5:]
		isZip = true
		return
	}

	// If no ".zip/" separator, check if the path itself ends with .zip
	if strings.HasSuffix(strings.ToLower(path), ".zip") {
		isZip = true
		zipFilePath = path
		pathInZip = ""
		return
	}

	return false, "", ""
}

type zipMemFileReader struct {
	reader     *bytes.Reader   // Reader for the in-memory content of the file in zip
	zipArchive *zip.ReadCloser // The main zip archive reader
}

func (zmfr *zipMemFileReader) Read(p []byte) (n int, err error) {
	return zmfr.reader.Read(p)
}

func (zmfr *zipMemFileReader) Seek(offset int64, whence int) (int64, error) {
	return zmfr.reader.Seek(offset, whence)
}

func (zmfr *zipMemFileReader) Close() error {
	// The bytes.Reader itself doesn't need closing, but we must close the main zip archive.
	return zmfr.zipArchive.Close()
}

// joinSearchPath joins paths used by SearchFile without allowing a relative reference to escape a zip archive.
func joinSearchPath(base, name string) string {
	base = filepath.ToSlash(base)
	name = filepath.ToSlash(name)
	if isZip, zipFile, pathInZip := IsZipPath(base); isZip {
		inner := path.Join("/", pathInZip, strings.TrimLeft(name, "/"))
		inner = strings.TrimPrefix(inner, "/")
		if inner == "" || inner == "." {
			return zipFile
		}
		return zipFile + "/" + inner
	}
	if base == "" {
		return name
	}
	return filepath.ToSlash(filepath.Join(base, name))
}

// OpenFile opens a regular file or a file within a zip archive.
// For zip files, it reads the entire entry into memory to ensure full io.Seeker compatibility.
// It returns an io.ReadSeekCloser that must be closed by the caller.
func OpenFile(filename string) (io.ReadSeekCloser, error) {
	filename = filepath.ToSlash(filename)
	isZip, zipFilePath, pathInZip := IsZipPath(filename)
	if isZip {
		zr, err := zip.OpenReader(zipFilePath)
		if err != nil {
			f, err2 := os.Open(filename)
			if err2 != nil {
				return nil, fmt.Errorf("opening zip archive %s: %w", zipFilePath, err)
			}
			return f, nil
		}

		if pathInZip == "" {
			zr.Close() // Close the main archive if we're not reading a specific file from it.
			return nil, fmt.Errorf("path inside zip archive not specified for %s", filename)
		}

		var targetFile *zip.File
		pathInZipLower := strings.ToLower(pathInZip)
		for _, f := range zr.File {
			if strings.ToLower(filepath.ToSlash(f.Name)) == pathInZipLower {
				targetFile = f
				break
			}
		}

		if targetFile == nil {
			zr.Close()
			return nil, fmt.Errorf("file '%s' not found in zip archive '%s'", pathInZip, zipFilePath)
		}

		rc, err := targetFile.Open()
		if err != nil {
			zr.Close()
			return nil, fmt.Errorf("opening file '%s' in zip archive '%s': %w", pathInZip, zipFilePath, err)
		}

		// Read the entire content of the zip file entry into memory
		fileData, err := io.ReadAll(rc)
		rc.Close() // Close the individual file reader from the zip entry
		if err != nil {
			zr.Close() // Close the main zip archive on error
			return nil, fmt.Errorf("reading file '%s' from zip archive '%s': %w", pathInZip, zipFilePath, err)
		}

		// Create a bytes.Reader from the in-memory data
		// *bytes.Reader implements io.ReadSeeker
		bytesReader := bytes.NewReader(fileData)

		// Return our custom wrapper that closes the main zip archive
		return &zipMemFileReader{reader: bytesReader, zipArchive: zr}, nil
	}

	// Not a zip path, open as a normal file
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	return f, nil // *os.File implements io.ReadSeekCloser
}
