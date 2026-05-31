package service

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/xing-zr/gin-api-admin/config"
)

const (
	runtimeLogMaxBytesLegacy = 512 * 1024
	maxLineLimit             = 500
	maxByteChunk             = 512 * 1024
	readChunkSize            = 256 * 1024
	maxScanToken = 4 * 1024 * 1024
)

// RuntimeEntry runtime 目录下列表项（path 为相对 runtime 的路径，正斜杠）
type RuntimeEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

// RuntimeFileReadResult 分页读取日志文件
type RuntimeFileReadResult struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	Mode   string `json:"mode"`
	Content string `json:"content"`

	StartLine      int   `json:"startLine,omitempty"`
	LineCount      int   `json:"lineCount,omitempty"`
	HasMoreBefore  bool  `json:"hasMoreBefore"`
	HasMoreAfter   bool  `json:"hasMoreAfter"`
	RangeStartByte int64 `json:"rangeStartByte,omitempty"`
	RangeEndByte   int64 `json:"rangeEndByte,omitempty"`

	ByteOffset     int64 `json:"byteOffset,omitempty"`
	ByteLength     int   `json:"byteLength,omitempty"`
	NextByteOffset int64 `json:"nextByteOffset,omitempty"`
	ByteEof        bool  `json:"byteEof,omitempty"`

	LegacyTruncated bool `json:"truncated,omitempty"`
}

func joinRuntimeRoot(rel string) (abs string, err error) {
	root := filepath.Clean(config.Conf.Path.Runtime)
	rel = strings.TrimSpace(rel)
	rel = strings.Trim(rel, `/\`)
	rel = filepath.FromSlash(rel)
	joined := filepath.Join(root, rel)
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	joinedAbs, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}
	relOut, err := filepath.Rel(rootAbs, joinedAbs)
	if err != nil || strings.Contains(relOut, "..") {
		return "", errors.New("invalid path")
	}
	return joinedAbs, nil
}

// ListRuntime 列出 runtime 下某子目录内容（rel 为空表示 runtime 根目录）
func ListRuntime(rel string) ([]RuntimeEntry, error) {
	abs, err := joinRuntimeRoot(rel)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, errors.New("not a directory")
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	prefix := strings.Trim(rel, `/\`)
	prefix = filepath.ToSlash(prefix)
	out := make([]RuntimeEntry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if name == "." || name == ".." {
			continue
		}
		var subPath string
		if prefix == "" {
			subPath = name
		} else {
			subPath = prefix + "/" + name
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, RuntimeEntry{
			Name:    name,
			Path:    subPath,
			IsDir:   e.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

func openRuntimeFile(rel string) (abs string, size int64, relSlash string, err error) {
	abs, err = joinRuntimeRoot(rel)
	if err != nil {
		return "", 0, "", err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", 0, "", err
	}
	if st.IsDir() {
		return "", 0, "", errors.New("is a directory")
	}
	relSlash = filepath.ToSlash(strings.Trim(rel, `/\`))
	return abs, st.Size(), relSlash, nil
}

// ReadRuntimeLines 从文件头按行分页，startLine 为 0 基
func ReadRuntimeLines(rel string, startLine, lineLimit int) (*RuntimeFileReadResult, error) {
	if lineLimit < 1 {
		lineLimit = 200
	}
	if lineLimit > maxLineLimit {
		lineLimit = maxLineLimit
	}
	if startLine < 0 {
		startLine = 0
	}
	abs, size, relSlash, err := openRuntimeFile(rel)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), maxScanToken)

	for i := 0; i < startLine; i++ {
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				return nil, err
			}
			return &RuntimeFileReadResult{
				Path: relSlash, Size: size, Mode: "lines",
				StartLine: startLine, LineCount: 0,
				HasMoreBefore: startLine > 0, HasMoreAfter: false,
			}, nil
		}
	}

	var lines []string
	for len(lines) < lineLimit && sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	hasMoreAfter := sc.Scan()
	if err := sc.Err(); err != nil {
		return nil, err
	}

	content := strings.Join(lines, "\n")
	return &RuntimeFileReadResult{
		Path: relSlash, Size: size, Mode: "lines",
		Content:       content,
		StartLine:     startLine,
		LineCount:     len(lines),
		HasMoreBefore: startLine > 0,
		HasMoreAfter:  hasMoreAfter,
	}, nil
}

// ReadRuntimeTail 从文件末尾向前取最多 n 行
func ReadRuntimeTail(rel string, lineLimit int) (*RuntimeFileReadResult, error) {
	if lineLimit < 1 {
		lineLimit = 200
	}
	if lineLimit > maxLineLimit {
		lineLimit = maxLineLimit
	}
	abs, size, relSlash, err := openRuntimeFile(rel)
	if err != nil {
		return nil, err
	}
	if size == 0 {
		return &RuntimeFileReadResult{Path: relSlash, Size: 0, Mode: "tail", Content: ""}, nil
	}
	content, start, end, moreBefore, err := readLastNLinesBeforeExclusive(abs, size, lineLimit)
	if err != nil {
		return nil, err
	}
	return &RuntimeFileReadResult{
		Path: relSlash, Size: size, Mode: "tail",
		Content: content, LineCount: countLinesInString(content),
		HasMoreBefore: moreBefore, HasMoreAfter: false,
		RangeStartByte: start, RangeEndByte: end,
	}, nil
}

// ReadRuntimeTailOlder 取严格位于 beforeExclusive 之前的最后 n 行（字节偏移，不含该字节）
func ReadRuntimeTailOlder(rel string, beforeExclusive int64, lineLimit int) (*RuntimeFileReadResult, error) {
	if lineLimit < 1 {
		lineLimit = 200
	}
	if lineLimit > maxLineLimit {
		lineLimit = maxLineLimit
	}
	if beforeExclusive <= 0 {
		return nil, errors.New("beforeByte must be > 0")
	}
	abs, size, relSlash, err := openRuntimeFile(rel)
	if err != nil {
		return nil, err
	}
	if beforeExclusive > size {
		beforeExclusive = size
	}
	content, start, end, moreBefore, err := readLastNLinesBeforeExclusive(abs, beforeExclusive, lineLimit)
	if err != nil {
		return nil, err
	}
	return &RuntimeFileReadResult{
		Path: relSlash, Size: size, Mode: "tail_older",
		Content: content, LineCount: countLinesInString(content),
		HasMoreBefore: moreBefore, HasMoreAfter: true,
		RangeStartByte: start, RangeEndByte: end,
	}, nil
}

func countLinesInString(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// readLastNLinesBeforeExclusive 读取 [0, beforeExclusive) 内最后 n 个完整行（从文件末尾向前块读，避免大文件整段读入）
func readLastNLinesBeforeExclusive(abs string, beforeExclusive int64, n int) (content string, rangeStart, rangeEndExclusive int64, hasMoreBefore bool, err error) {
	if beforeExclusive <= 0 || n <= 0 {
		return "", 0, 0, false, nil
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", 0, 0, false, err
	}
	defer f.Close()

	var buf []byte
	pos := beforeExclusive
	for pos > 0 {
		readStart := pos - int64(readChunkSize)
		if readStart < 0 {
			readStart = 0
		}
		readLen := pos - readStart
		chunk := make([]byte, readLen)
		if _, err := f.ReadAt(chunk, readStart); err != nil {
			return "", 0, 0, false, err
		}
		buf = append(chunk, buf...)
		pos = readStart
		if pos == 0 {
			break
		}
		if bytes.Count(buf, []byte{'\n'}) >= n+1 {
			break
		}
	}
	bufStart := beforeExclusive - int64(len(buf))
	if bufStart > 0 && len(buf) > 0 {
		if i := bytes.IndexByte(buf, '\n'); i >= 0 {
			buf = buf[i+1:]
			bufStart += int64(i + 1)
		}
	}
	return sliceLastNLinesFromBuf(buf, bufStart, n)
}

func sliceLastNLinesFromBuf(buf []byte, bufStartInFile int64, n int) (content string, rangeStart, rangeEndExclusive int64, hasMoreBefore bool, err error) {
	if len(buf) == 0 {
		return "", 0, 0, false, nil
	}
	lines := bytes.Split(buf, []byte{'\n'})
	if len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := bytes.Join(lines, []byte{'\n'})
	idx := bytes.LastIndex(buf, out)
	if idx < 0 {
		idx = 0
	}
	rangeStart = bufStartInFile + int64(idx)
	rangeEndExclusive = rangeStart + int64(len(out))
	hasMoreBefore = rangeStart > 0
	return string(out), rangeStart, rangeEndExclusive, hasMoreBefore, nil
}

// ReadRuntimeBytes 按字节分页
func ReadRuntimeBytes(rel string, byteOffset int64, byteLimit int) (*RuntimeFileReadResult, error) {
	if byteLimit < 1 {
		byteLimit = 65536
	}
	if byteLimit > maxByteChunk {
		byteLimit = maxByteChunk
	}
	if byteOffset < 0 {
		byteOffset = 0
	}
	abs, size, relSlash, err := openRuntimeFile(rel)
	if err != nil {
		return nil, err
	}
	if byteOffset >= size {
		return &RuntimeFileReadResult{
			Path: relSlash, Size: size, Mode: "bytes",
			Content: "", ByteOffset: byteOffset, ByteLength: 0,
			NextByteOffset: size, ByteEof: true,
		}, nil
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := f.Seek(byteOffset, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(byteLimit)))
	if err != nil {
		return nil, err
	}
	next := byteOffset + int64(len(b))
	eof := next >= size
	return &RuntimeFileReadResult{
		Path: relSlash, Size: size, Mode: "bytes",
		Content: string(b), ByteOffset: byteOffset, ByteLength: len(b),
		NextByteOffset: next, ByteEof: eof,
		HasMoreAfter: !eof,
	}, nil
}

// ReadRuntimeFileLegacy 无分页参数时：整文件或末尾 512KB
func ReadRuntimeFileLegacy(rel string) (*RuntimeFileReadResult, error) {
	abs, size, relSlash, err := openRuntimeFile(rel)
	if err != nil {
		return nil, err
	}
	res := &RuntimeFileReadResult{Path: relSlash, Size: size, Mode: "legacy"}
	if size <= runtimeLogMaxBytesLegacy {
		b, err := os.ReadFile(abs)
		if err != nil {
			return nil, err
		}
		res.Content = string(b)
		res.LegacyTruncated = false
		return res, nil
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	start := size - runtimeLogMaxBytesLegacy
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(f, runtimeLogMaxBytesLegacy))
	if err != nil {
		return nil, err
	}
	res.Content = string(b)
	res.LegacyTruncated = true
	return res, nil
}
