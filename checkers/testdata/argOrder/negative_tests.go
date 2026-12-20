package checker_test

import (
	"bytes"
	"path/filepath"
	"strings"
)

func nonConstArgs(s1, s2 string, b1, b2 []byte) {
	_ = strings.HasPrefix(s1, s2)
	_ = bytes.HasPrefix(b1, b2)

	x := byte('x')
	_ = bytes.HasPrefix([]byte{x}, b1)
	_ = bytes.HasPrefix([]byte(s1), b1)
	_ = strings.SplitN(s1, s2, 2)
	_ = bytes.SplitN(b1, b2, 2)
	_ = strings.SplitAfter(s1, s2)
	_ = bytes.SplitAfter(b1, b2)
	_ = strings.SplitAfterN(s1, s2, 2)
	_ = bytes.SplitAfterN(b1, b2, 2)
}

func constOnlyArgs() {
	_ = strings.HasPrefix("", "http://")
	_ = bytes.HasPrefix([]byte{}, []byte("http://"))
	_ = bytes.HasPrefix([]byte{}, []byte{'h', 't', 't', 'p', ':', '/', '/'})
	_ = strings.Contains("", ":")
	_ = bytes.Contains([]byte{}, []byte(":"))
	_ = strings.TrimPrefix("", ":")
	_ = bytes.TrimPrefix([]byte{}, []byte(":"))
	_ = strings.TrimSuffix("", ":")
	_ = bytes.TrimSuffix([]byte{}, []byte(":"))
	_ = strings.Split("", "/")
	_ = bytes.Split([]byte{}, []byte("/"))
	_ = strings.SplitN("a/b", "/", 2)
	_ = bytes.SplitN([]byte("a/b"), []byte("/"), 2)
	_ = strings.SplitAfter("a/b", "/")
	_ = bytes.SplitAfter([]byte("a/b"), []byte("/"))
	_ = strings.SplitAfterN("a/b", "/", 2)
	_ = bytes.SplitAfterN([]byte("a/b"), []byte("/"), 2)
}

func properArgsOrder(s string, b []byte) {
	_ = strings.HasPrefix(s, "http://")
	_ = bytes.HasPrefix(b, []byte("http://"))
	_ = bytes.HasPrefix(b, []byte{'h', 't', 't', 'p', ':', '/', '/'})
	_ = strings.Contains(s, ":")
	_ = bytes.Contains(b, []byte(":"))
	_ = strings.TrimPrefix(s, ":")
	_ = bytes.TrimPrefix(b, []byte(":"))
	_ = strings.TrimSuffix(s, ":")
	_ = bytes.TrimSuffix(b, []byte(":"))
	_ = strings.Split(s, "/")
	_ = bytes.Split(b, []byte("/"))
	_ = strings.SplitN(s, "/", 2)
	_ = bytes.SplitN(b, []byte("/"), 2)
	_ = strings.SplitAfter(s, "/")
	_ = bytes.SplitAfter(b, []byte("/"))
	_ = strings.SplitAfterN(s, "/", 2)
	_ = bytes.SplitAfterN(b, []byte("/"), 2)
}

func trimSuffix() {
	// See #963.
	const configFileName = "foo.json"
	_ = strings.TrimSuffix(configFileName, filepath.Ext(configFileName))
}
