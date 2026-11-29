package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const wantJapanese = "回答・ドキュメント・コメントは日本語で書く。\n"
const wantEmacs = "## Markdown の書き方(Emacs で読む前提)\n\n" +
	"- HTML コメント(`<!-- ... -->`)の直後には、空行を1つ入れる。\n" +
	"- コメントが連続している場合や、1つのコメントが複数行にわたる場合は、間に空行を入れず、続けて書いてよい。\n" +
	"- コードブロックの開始行は、言語名の前にコロンを付ける。\n" +
	"  - 良い例: `````:mermaid ``、`` ```:ts ``\n" +
	"  - 悪い例: `` ```mermaid ``、`` ```ts ``\n"

func invokeCommon(input string, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := runWithInput(append([]string{"common"}, args...), strings.NewReader(input), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestCommonWritesEmbeddedJapanese(t *testing.T) {
	conf := config(t)
	code, out, stderr := invokeCommon("", "ja")
	if code != 0 || out != "" || stderr != "" {
		t.Fatalf("common ja: %d %q %q", code, out, stderr)
	}
	if got := read(t, filepath.Join(conf, "architecture-md", "common.md")); got != wantJapanese {
		t.Fatalf("common.md = %q", got)
	}
}

func TestCommonFakeFSOrderSeparatorAndFinalNewline(t *testing.T) {
	conf := config(t)
	parts := fstest.MapFS{
		"commonparts/ja.md":    {Data: []byte("日本語\n\n")},
		"commonparts/emacs.md": {Data: []byte("Emacs")},
	}
	for _, tc := range []struct {
		names []string
		want  string
	}{
		{[]string{"ja", "emacs"}, "日本語\n\nEmacs\n"},
		{[]string{"emacs", "ja"}, "Emacs\n\n日本語\n"},
	} {
		var out, errOut bytes.Buffer
		if err := writeCommon(parts, tc.names, true, strings.NewReader(""), &out, &errOut); err != nil {
			t.Fatal(err)
		}
		if got := read(t, filepath.Join(conf, "architecture-md", "common.md")); got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.names, got, tc.want)
		}
	}
}

func TestCommonExistingConfirmationAndYes(t *testing.T) {
	for _, tc := range []struct {
		name, input  string
		yes, replace bool
	}{
		{name: "N", input: "N\n"},
		{name: "default", input: "\n"},
		{name: "EOF"},
		{name: "EOF-after-y", input: "y"},
		{name: "n", input: "n\n"},
		{name: "YES-rejected", input: "YES\n"},
		{name: "spaces-rejected", input: " yes \n"},
		{name: "other", input: "ok\n"},
		{name: "y", input: "y\n", replace: true},
		{name: "Y", input: "Y\n", replace: true},
		{name: "yes", input: "yes\n", replace: true},
		{name: "flag", yes: true, replace: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conf := config(t)
			path := filepath.Join(conf, "architecture-md", "common.md")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			const original = "元の内容\r\n\x00"
			write(t, path, original)
			args := []string{"ja"}
			if tc.yes {
				args = []string{"--yes", "ja"}
			}
			code, out, stderr := invokeCommon(tc.input, args...)
			prompt := "common.md が既にあります。置き換えますか? [y/N]"
			if tc.yes {
				prompt = ""
			}
			if code != 0 || out != "" || stderr != prompt {
				t.Fatalf("confirmation: %d %q %q", code, out, stderr)
			}
			want := original
			if tc.replace {
				want = wantJapanese
			}
			if got := read(t, path); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
			entries, err := os.ReadDir(filepath.Dir(path))
			if err != nil || len(entries) != 1 || entries[0].Name() != "common.md" {
				t.Fatalf("一時ファイルが残った: %v %v", entries, err)
			}
		})
	}
}

func TestCommonUnknownNameDoesNotWriteAndListsAvailable(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "new", true: "existing"}[existing], func(t *testing.T) {
			conf := config(t)
			folder := filepath.Join(conf, "architecture-md")
			path := filepath.Join(folder, "common.md")
			const original = "変更禁止\r\n\x00"
			if existing {
				if err := os.MkdirAll(folder, 0755); err != nil {
					t.Fatal(err)
				}
				write(t, path, original)
			}
			code, out, stderr := invokeCommon("y\n", "--yes", "ja", "unknown")
			if code == 0 || out != "" || !strings.Contains(stderr, "使える名前: emacs, ja") || strings.Contains(stderr, "置き換えますか") {
				t.Fatalf("unknown: %d %q %q", code, out, stderr)
			}
			if existing {
				if read(t, path) != original {
					t.Fatal("既存ファイルが変わった")
				}
			} else if _, err := os.Stat(folder); !os.IsNotExist(err) {
				t.Fatalf("検証前に書き込まれた: %v", err)
			}
		})
	}
}

func TestCommonRejectsInvalidAndDuplicateNames(t *testing.T) {
	for _, names := range [][]string{{".."}, {"ja/emacs"}, {"JA"}, {""}, {"ja", "ja"}} {
		t.Run(strings.Join(names, "+"), func(t *testing.T) {
			conf := config(t)
			code, _, stderr := invokeCommon("", names...)
			if code == 0 || stderr == "" {
				t.Fatalf("%v: %d %q", names, code, stderr)
			}
			if _, err := os.Stat(filepath.Join(conf, "architecture-md")); !os.IsNotExist(err) {
				t.Fatalf("検証前に書き込まれた: %v", err)
			}
		})
	}
}

func TestCommonNoArgumentsListsEmbeddedNames(t *testing.T) {
	conf := config(t)
	code, out, stderr := invokeCommon("")
	if code != 0 || out != "emacs\nja\n" || stderr != "" {
		t.Fatalf("list: %d %q %q", code, out, stderr)
	}
	if _, err := os.Stat(filepath.Join(conf, "architecture-md")); !os.IsNotExist(err) {
		t.Fatal("一覧表示で設定を書き込んだ")
	}
}

func TestCommonThenInitIncludesRulesInAgentsBlock(t *testing.T) {
	conf := config(t)
	code, out, stderr := invokeCommon("", "ja", "emacs")
	if code != 0 || out != "" || stderr != "" {
		t.Fatalf("common: %d %q %q", code, out, stderr)
	}
	want := wantJapanese + "\n" + wantEmacs
	if got := read(t, filepath.Join(conf, "architecture-md", "common.md")); got != want {
		t.Fatalf("組み込み部品の連結: %q", got)
	}
	dir := t.TempDir()
	requireSuccess(t, "init", "--dir", dir)
	agents := read(t, filepath.Join(dir, "AGENTS.md"))
	if !strings.Contains(agents, want+"<!-- archmd:end -->\n") || !strings.HasPrefix(agents, "<!-- archmd:start v") {
		t.Fatalf("ブロックに共通ルールがない: %q", agents)
	}
}

func TestCommonLeavesTemplateOutputAndArgumentRejectionUnchanged(t *testing.T) {
	config(t)
	setTestVersion(t, "0.3.1")
	// コマンド処理と独立した埋め込み原文を従来の期待値とする。
	want := strings.Replace(read(t, filepath.Join("embed", "architecture.md")), "{{VERSION}}", "0.3.1", 1)
	for _, afterCommon := range []bool{false, true} {
		if afterCommon {
			if code, _, stderr := invokeCommon("", "ja"); code != 0 {
				t.Fatal(stderr)
			}
		}
		code, out, stderr := invoke("template")
		if code != 0 || out != want || stderr != "" {
			t.Fatalf("template: %d %q %q", code, out, stderr)
		}
		code, out, stderr = invoke("template", "ja")
		if code != 2 || out != "" || !strings.Contains(stderr, "positional arguments are not accepted") {
			t.Fatalf("template ja: %d %q %q", code, out, stderr)
		}
	}
}

func TestCommonHelp(t *testing.T) {
	config(t)
	for _, args := range [][]string{{"help"}, {"--help"}, {"common", "--help"}} {
		code, out, stderr := invoke(args...)
		if code != 0 || !strings.Contains(out+stderr, commonHelp) {
			t.Fatalf("%v: %d %q %q", args, code, out, stderr)
		}
	}
}

func TestCommonRenameFailureCleansTemporaryFile(t *testing.T) {
	conf := config(t)
	path := filepath.Join(conf, "architecture-md", "common.md")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(path, "keep"), "保持\x00")
	code, _, stderr := invokeCommon("", "--yes", "ja")
	if code == 0 || stderr == "" {
		t.Fatalf("rename failure: %d %q", code, stderr)
	}
	if read(t, filepath.Join(path, "keep")) != "保持\x00" {
		t.Fatal("配置失敗時に既存の内容が変わった")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != "common.md" {
		t.Fatalf("一時ファイルが残った: %v %v", entries, err)
	}
}
