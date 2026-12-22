package wght

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 平均分配公式 (MiSansVF 150-700, 与用户示例一致)
func TestAveragedAxis(t *testing.T) {
	want := map[int]int{100: 150, 200: 233, 300: 316, 400: 400, 500: 460, 600: 520, 700: 580, 800: 640, 900: 700}
	for w, v := range want {
		if got := AveragedAxis(150, 700, w); got != v {
			t.Errorf("AveragedAxis(150,700,%d) = %d, want %d", w, got, v)
		}
	}
}

func extractAttrs(family string) ([]int, []int) {
	var ws, axes []int
	for _, line := range strings.Split(family, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "<font weight=") {
			var w int
			if _, err := fmt.Sscanf(line, "<font weight=\"%d\"", &w); err == nil {
				ws = append(ws, w)
			}
		}
		if strings.Contains(line, `<axis tag="wght" stylevalue="`) {
			var v int
			if _, err := fmt.Sscanf(line, "<axis tag=\"wght\" stylevalue=\"%d\"", &v); err == nil {
				axes = append(axes, v)
			}
		}
	}
	return ws, axes
}

func TestGenerateFamilyTrim(t *testing.T) {
	family := GenerateFamily(150, 700, 1, nil)
	ws, axes := extractAttrs(family)
	want := []int{200, 300, 400, 500, 600, 700}
	if len(ws) != len(want) {
		t.Fatalf("裁切 weight = %v, want %v", ws, want)
	}
	for i := range want {
		if ws[i] != want[i] || axes[i] != want[i] {
			t.Errorf("裁切第 %d 项 weight=%d axis=%d, want %d/%d", i, ws[i], axes[i], want[i], want[i])
		}
	}
}

func TestGenerateFamilyAvg(t *testing.T) {
	family := GenerateFamily(150, 700, 2, nil)
	ws, axes := extractAttrs(family)
	wantW := []int{100, 200, 300, 400, 500, 600, 700, 800, 900}
	wantA := []int{150, 233, 316, 400, 460, 520, 580, 640, 700}
	if len(ws) != 9 {
		t.Fatalf("平均 weight = %v", ws)
	}
	for i := range wantW {
		if ws[i] != wantW[i] || axes[i] != wantA[i] {
			t.Errorf("平均第 %d 项 weight=%d axis=%d, want %d/%d", i, ws[i], axes[i], wantW[i], wantA[i])
		}
	}
}

func TestGenerateFamilyCustom(t *testing.T) {
	m := map[int]int{150: 180, 250: 300, 400: 400, 700: 650}
	family := GenerateFamily(150, 700, 3, m)
	ws, axes := extractAttrs(family)
	wantW := []int{150, 250, 400, 700}
	wantA := []int{180, 300, 400, 650}
	for i := range wantW {
		if ws[i] != wantW[i] || axes[i] != wantA[i] {
			t.Errorf("自定义第 %d 项 weight=%d axis=%d, want %d/%d", i, ws[i], axes[i], wantW[i], wantA[i])
		}
	}
}

func TestApplyWghtMode(t *testing.T) {
	xml := "<?xml version=\"1.0\"?>\n<familyset>\n    <!-- #ifdef OPLUS_FEATURE_FONT_FLIP -->\n" +
		"    <family name=\"sans-serif\">\n        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\" />\n        </font>\n    </family>\n" +
		"    <!-- #endif -->\n</familyset>\n"
	replaced := ApplyWghtMode(xml, 2, 150, 700, nil)
	if !strings.Contains(replaced, "OPLUS_FEATURE_FONT_FLIP") {
		t.Error("覆写后 #ifdef 注释丢失")
	}
	if !strings.Contains(replaced, `stylevalue="233"`) {
		t.Error("覆写后缺少平均分配值 233")
	}
	if strings.Count(replaced, "<family name=\"sans-serif\">") != 1 {
		t.Error("sans-serif family 数量异常")
	}
	// mode 0 原样
	if ApplyWghtMode(xml, 0, 150, 700, nil) != xml {
		t.Error("mode=0 应原样返回")
	}
}

// 所有生效家族 (sans-serif / sys-sans-en / zh-Hans / zh-Hant) 都应被覆写,
// 保证中英文都有正确的字重映射 (issue #7)
func TestApplyWghtModeAllFamilies(t *testing.T) {
	xml := "<?xml version=\"1.0\"?>\n<familyset version=\"23\">\n" +
		"    <family name=\"sans-serif\">\n        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\" />\n        </font>\n    </family>\n" +
		"    <family name=\"sys-sans-en\">\n        <font weight=\"100\" style=\"normal\" postScriptName=\"OPlusSansEn\">SysSans-En-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n    </family>\n" +
		"    <family lang=\"zh-Hans\">\n        <font weight=\"100\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n        <font weight=\"400\" style=\"normal\" fallbackFor=\"serif\"\n" +
		"            postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n        </font>\n    </family>\n" +
		"    <family lang=\"zh-Hant,zh-Bopo\">\n        <font weight=\"100\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_TC\">SysSans-Hant-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n    </family>\n" +
		"</familyset>\n"
	replaced := ApplyWghtMode(xml, 2, 150, 700, nil)
	for _, tag := range []string{
		`<family name="sans-serif">`,
		`<family name="sys-sans-en">`,
		`<family lang="zh-Hans">`,
		`<family lang="zh-Hant,zh-Bopo">`,
	} {
		if strings.Count(replaced, tag) != 1 {
			t.Errorf("覆写后应保留且只出现一次 %s", tag)
		}
	}
	// zh-Hans 家族应保留 serif fallback 条目
	if !strings.Contains(replaced, `fallbackFor="serif"`) {
		t.Error("zh-Hans 家族丢失 fallbackFor=\"serif\" 条目")
	}
	// 各家族字号都应含平均分配后的 200 -> 233
	if strings.Count(replaced, `stylevalue="233"`) != 4 {
		t.Errorf("各家族应有 4 处 233 轴值, 实际 %d", strings.Count(replaced, `stylevalue="233"`))
	}
}

// 段内有嵌套 family (如 sans-serif-black) 时, 必须配对正确的 </family>,
// 不能把嵌套段的闭合当成外层闭合导致尾部丢失 (曾导致无法开机)
func TestApplyWghtModeNestedFamily(t *testing.T) {
	xml := "<?xml version=\"1.0\"?>\n<familyset>\n" +
		"    <!-- #ifdef OPLUS_FEATURE_FONT_FLIP -->\n" +
		"    <family name=\"sans-serif\">\n" +
		"        <family name=\"sans-serif-black\">\n" +
		"            <font weight=\"900\" style=\"normal\">Black.ttf\n" +
		"                <axis tag=\"wght\" stylevalue=\"900\" />\n" +
		"            </font>\n" +
		"        </family>\n" +
		"        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\" />\n" +
		"        </font>\n" +
		"    </family>\n" +
		"    <!-- #endif -->\n" +
		"    <family name=\"sans-serif-medium\">\n" +
		"        <font weight=\"500\" style=\"normal\">Medium.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"500\" />\n" +
		"        </font>\n" +
		"    </family>\n" +
		"</familyset>\n"
	replaced := ApplyWghtMode(xml, 2, 150, 700, nil)
	// 后续的 sans-serif-medium 段必须完整保留 (嵌套闭合误配会导致其被切掉)
	if !strings.Contains(replaced, `<family name="sans-serif-medium">`) {
		t.Fatal("覆写后丢失了 sans-serif-medium 段")
	}
	if strings.Contains(replaced, `<family name="sans-serif-black">`) {
		t.Error("sans-serif-black 嵌套段未随段替换被移除")
	}
	// 闭合标签数量应与开始标签数量一致 (结构完整)
	open := strings.Count(replaced, "<family ")
	closeN := strings.Count(replaced, "</family>")
	if open != closeN {
		t.Errorf("family 标签不平衡: open=%d close=%d\n%s", open, closeN, replaced)
	}
	if !strings.HasSuffix(replaced, "</familyset>\n") {
		t.Errorf("文件末尾被破坏:\n%s", replaced)
	}
}

// 段首不应被重复缩进 (原行缩进 + 生成段自带缩进)
func TestApplyWghtModeNoDoubleIndent(t *testing.T) {
	xml := "<familyset>\n" +
		"    <family name=\"sans-serif\">\n" +
		"        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\" />\n" +
		"        </font>\n" +
		"    </family>\n" +
		"</familyset>\n"
	replaced := ApplyWghtMode(xml, 1, 100, 900, nil)
	if strings.Contains(replaced, "        <family name=\"sans-serif\">") {
		t.Errorf("段首出现重复缩进 (8 空格):\n%s", replaced)
	}
	if !strings.Contains(replaced, "    <family name=\"sans-serif\">") {
		t.Errorf("段首应为 4 空格缩进:\n%s", replaced)
	}
}

// ApplyToDir 只覆写主配置 fonts.xml, sync 时复制到各派生配置 (issue #7)
func TestApplyToDirSync(t *testing.T) {
	dir := t.TempDir()
	mkfile := func(rel, content string) {
		p := dir + "/" + rel
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	base := "<familyset>\n" +
		"    <family name=\"sans-serif\">\n" +
		"        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\" />\n" +
		"        </font>\n" +
		"    </family>\n" +
		"</familyset>\n"
	mkfile(SourceXMLRel, base)
	// 派生配置预置旧内容, 验证被覆盖
	for _, rel := range DerivedXMLRel {
		mkfile(rel, "<familyset>\n</familyset>\n")
	}

	changed, err := ApplyToDir(dir, 2, 150, 700, nil, true)
	if err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	// 1 份主配置 + 5 份派生 = 6
	if changed != 1+len(DerivedXMLRel) {
		t.Fatalf("changed = %d, want %d", changed, 1+len(DerivedXMLRel))
	}
	src, err := os.ReadFile(dir + "/" + SourceXMLRel)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range DerivedXMLRel {
		data, err := os.ReadFile(dir + "/" + rel)
		if err != nil {
			t.Fatalf("派生配置缺失 %s: %v", rel, err)
		}
		if string(data) != string(src) {
			t.Errorf("派生配置 %s 与 fonts.xml 不一致", rel)
		}
	}
	if !strings.Contains(string(src), `stylevalue="233"`) {
		t.Error("覆写后应含平均分配值 233")
	}
}

// mode 0 + sync: 不改内容, 仅把 fonts.xml 复制到派生配置 (customize.sh 用)
func TestApplyToDirSyncMode0(t *testing.T) {
	dir := t.TempDir()
	base := "<familyset>\n</familyset>\n"
	if err := os.MkdirAll(dir+"/system/etc", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/"+SourceXMLRel, []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := ApplyToDir(dir, 0, 100, 900, nil, true)
	if err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	if changed != len(DerivedXMLRel) {
		t.Fatalf("mode0+sync changed = %d, want %d", changed, len(DerivedXMLRel))
	}
	for _, rel := range DerivedXMLRel {
		data, err := os.ReadFile(dir + "/" + rel)
		if err != nil {
			t.Fatalf("派生配置缺失 %s: %v", rel, err)
		}
		if string(data) != base {
			t.Errorf("派生配置 %s 内容不一致", rel)
		}
	}
}

func TestWriteFileAtomicReplacement(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "fonts.xml")
	if pattern := atomicTempPattern(target); !strings.Contains(pattern, ".fontmm-tmp-") || strings.HasSuffix(pattern, ".xml") {
		t.Fatalf("临时文件模板不符合约定: %q", pattern)
	}
	oldContent := strings.Repeat("old-content-", 256)
	if err := os.WriteFile(target, []byte(oldContent), 0o600); err != nil {
		t.Fatal(err)
	}
	oldFile, err := os.Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer oldFile.Close()

	newContent := "new"
	if err := writeFileAtomic(target, []byte(newContent)); err != nil {
		t.Fatalf("writeFileAtomic: %v", err)
	}

	gotOld, err := io.ReadAll(oldFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotOld) != oldContent {
		t.Errorf("旧句柄内容被改变: got %q, want %q", gotOld, oldContent)
	}
	gotNew, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotNew) != newContent {
		t.Errorf("新路径内容 = %q, want %q", gotNew, newContent)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Errorf("目标权限 = %o, want 644", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "fonts.xml" {
		t.Errorf("目录中存在临时文件残留: %v", entries)
	}
}

func TestWriteFileAtomicRenameFailureKeepsTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "fonts.xml")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(target, "keep")
	if err := os.WriteFile(sentinel, []byte("unchanged"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writeFileAtomic(target, []byte("new")); err == nil {
		t.Fatal("目标为目录时 writeFileAtomic 应失败")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("失败后原目标目录被替换")
	}
	got, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "unchanged" {
		t.Errorf("失败后原目标内容被改变: %q", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "fonts.xml" {
		t.Errorf("失败后存在临时文件残留: %v", entries)
	}
}

func TestApplyToDirAtomicWrites(t *testing.T) {
	dir := t.TempDir()
	oldXML := "<?xml version=\"1.0\"?>\n<familyset>\n" +
		"    <family name=\"sans-serif\">\n" +
		"        <!-- " + strings.Repeat("padding-", 1024) + " -->\n" +
		"        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf</font>\n" +
		"    </family>\n" +
		"</familyset>\n"
	targets := append([]string{SourceXMLRel}, DerivedXMLRel...)
	oldFiles := make(map[string]*os.File, len(targets))
	wantPaths := make(map[string]bool, len(targets))
	for _, rel := range targets {
		p := filepath.Join(dir, rel)
		wantPaths[filepath.Clean(p)] = true
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(oldXML), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		oldFiles[rel] = f
		t.Cleanup(func() { _ = f.Close() })
	}

	changed, err := ApplyToDir(dir, 2, 150, 700, nil, true)
	if err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	if changed != len(targets) {
		t.Fatalf("changed = %d, want %d", changed, len(targets))
	}
	newSource, err := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	if err != nil {
		t.Fatal(err)
	}
	if len(newSource) >= len(oldXML) {
		t.Fatalf("测试前提失败: 新内容长度 %d 应短于旧内容 %d", len(newSource), len(oldXML))
	}
	for _, rel := range targets {
		gotOld, err := io.ReadAll(oldFiles[rel])
		if err != nil {
			t.Fatal(err)
		}
		if string(gotOld) != oldXML {
			t.Errorf("%s 旧句柄未保留旧内容", rel)
		}
		p := filepath.Join(dir, rel)
		gotNew, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if string(gotNew) != string(newSource) {
			t.Errorf("%s 新内容与 fonts.xml 不一致", rel)
		}
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o644 {
			t.Errorf("%s 权限 = %o, want 644", rel, info.Mode().Perm())
		}
	}

	var gotPaths []string
	if err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			gotPaths = append(gotPaths, filepath.Clean(path))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(gotPaths) != len(wantPaths) {
		t.Errorf("存在临时文件残留: got %v, want %v", gotPaths, wantPaths)
	}
	for _, p := range gotPaths {
		if !wantPaths[p] {
			t.Errorf("存在意外文件残留: %s", p)
		}
	}
}

func TestNearestWeight(t *testing.T) {
	avail := []int{300, 400, 500, 700}
	cases := map[int]int{
		100:  300,
		200:  300,
		300:  300,
		400:  400,
		500:  500,
		600:  700, // 与 500/700 等距, >=400 偏向更重
		700:  700,
		800:  700,
		900:  700,
		1000: 700,
	}
	for target, want := range cases {
		if got := NearestWeight(avail, target); got != want {
			t.Errorf("NearestWeight(%v, %d) = %d, want %d", avail, target, got, want)
		}
	}
	// 无 400 时, 300/500 等距下 400 取 500, 200/400 等距下 300 取 200
	if got := NearestWeight([]int{300, 500}, 400); got != 500 {
		t.Errorf("NearestWeight([300,500], 400) = %d, want 500", got)
	}
	if got := NearestWeight([]int{200, 400}, 300); got != 200 {
		t.Errorf("NearestWeight([200,400], 300) = %d, want 200", got)
	}
}

// 混合模式 + 缺失字重回退 + 繁体/英文回退简体 + 切回单字体还原 backup
func TestApplyToDirMultiAndMixedRoundtrip(t *testing.T) {
	dir := t.TempDir()
	mkfile := func(rel, content string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pristine := "<?xml version=\"1.0\"?>\n<familyset version=\"23\">\n" +
		"    <family name=\"sans-serif\">\n" +
		"        <font weight=\"100\" style=\"normal\">SysFont-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"100\" />\n        </font>\n" +
		"        <font weight=\"400\" style=\"normal\">SysFont-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"400\" />\n        </font>\n" +
		"        <font weight=\"700\" style=\"normal\">SysFont-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"700\" />\n        </font>\n" +
		"    </family>\n" +
		"    <family name=\"sys-sans-en\">\n" +
		"        <font weight=\"100\" style=\"normal\" postScriptName=\"OPlusSansEn\">SysSans-En-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n" +
		"        <font weight=\"1000\" style=\"normal\" postScriptName=\"OPlusSansEn\">SysSans-En-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"1000\"/>\n        </font>\n" +
		"    </family>\n" +
		"    <family lang=\"zh-Hans\">\n" +
		"        <font weight=\"100\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n" +
		"        <font weight=\"400\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"400\"/>\n        </font>\n" +
		"        <font weight=\"400\" style=\"normal\" fallbackFor=\"serif\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf</font>\n" +
		"        <font weight=\"700\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"700\"/>\n        </font>\n" +
		"        <font weight=\"1000\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_SC\">SysSans-Hans-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"1000\"/>\n        </font>\n" +
		"    </family>\n" +
		"    <family lang=\"zh-Hant,zh-Bopo\">\n" +
		"        <font weight=\"400\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_TC\">SysSans-Hant-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"400\"/>\n        </font>\n" +
		"        <font weight=\"700\" style=\"normal\" postScriptName=\"OPPO_Sans_4.0_TC\">SysSans-Hant-Regular.ttf\n            <axis tag=\"wght\" stylevalue=\"700\"/>\n        </font>\n" +
		"    </family>\n" +
		"</familyset>\n"

	mkfile(SourceXMLRel, pristine)
	mkfile(BackupXMLRel, pristine)

	// 场景 1: 简体多字重 (400, 700), 繁体未设回退简体多字重, 英文单字体可变覆写 (mode=2, 200-700)
	mkfile("FONTS/slot-modes.txt", "hans=multi\nhant=single\nen=single\n")
	mkfile("FONTS/multi/hans/400.ttf", "r")
	mkfile("FONTS/multi/hans/700.ttf", "b")
	mkfile("FONTS/en.ttf", "en")

	if _, err := ApplyToDir(dir, 2, 200, 700, nil, true); err != nil {
		t.Fatalf("ApplyToDir mixed: %v", err)
	}
	gotBytes, err := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	// sans-serif 仍应走可变覆写 (200 -> 266)
	if !strings.Contains(got, `<axis tag="wght" stylevalue="266" />`) {
		t.Errorf("英文单字体可变覆写未生效:\n%s", got)
	}
	// zh-Hans 应使用静态多字重映射: 400 -> SysSans-Hans-Regular.ttf, 700/1000 -> FontMM-Hans-700.ttf, 不含 wght 轴
	if !strings.Contains(got, `>SysSans-Hans-Regular.ttf</font>`) || !strings.Contains(got, `>FontMM-Hans-700.ttf</font>`) {
		t.Errorf("简体多字重条目缺失:\n%s", got)
	}
	// 繁体未设置 hant.ttf, 应回退指向 hans 的多字重文件
	if strings.Contains(got, `SysSans-Hant-Regular.ttf`) {
		t.Errorf("繁体未设置时应回退简体多字重文件:\n%s", got)
	}
	// 场景 2: 全部切回单字体且 wght mode=0, 应从 backup/fonts.xml 完整还原
	mkfile("FONTS/slot-modes.txt", "hans=single\nhant=single\nen=single\n")
	if _, err := ApplyToDir(dir, 0, 100, 900, nil, true); err != nil {
		t.Fatalf("ApplyToDir reset: %v", err)
	}
	restored, err := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != pristine {
		t.Errorf("切回 single mode=0 后未能完整还原纯净 XML:\n%s", string(restored))
	}
}

// serif fallback 必须带 wght 轴, 且裁切掉 400 时不能消失 (issue #28)
func TestSerifFallbackAxis(t *testing.T) {
	xml := "<familyset>\n    <family lang=\"zh-Hans\">\n" +
		"        <font weight=\"400\" style=\"normal\">SysSans-Hans-Regular.ttf</font>\n" +
		"    </family>\n</familyset>\n"

	// 平均分配: serif 条目应带映射后的 400 轴
	out := ApplyWghtMode(xml, 2, 150, 700, nil)
	if !strings.Contains(out, "fallbackFor=\"serif\"") {
		t.Fatal("mode=2 丢失 serif fallback")
	}
	serif := out[strings.Index(out, "fallbackFor=\"serif\""):]
	if !strings.Contains(serif[:strings.Index(serif, "</font>")], `stylevalue="400"`) {
		t.Errorf("mode=2 serif 条目应带 wght=400 轴:\n%s", out)
	}

	// 裁切 min=500: 400 条目被裁掉, serif 仍在且轴钳制到 500
	out = ApplyWghtMode(xml, 1, 500, 900, nil)
	if strings.Contains(out, `<font weight="400" style="normal"  postScriptName`) {
		t.Errorf("mode=1 min=500 不应保留 400 普通条目:\n%s", out)
	}
	if !strings.Contains(out, "fallbackFor=\"serif\"") {
		t.Fatalf("mode=1 min=500 丢失 serif fallback:\n%s", out)
	}
	serif = out[strings.Index(out, "fallbackFor=\"serif\""):]
	if !strings.Contains(serif[:strings.Index(serif, "</font>")], `stylevalue="500"`) {
		t.Errorf("mode=1 min=500 serif 轴应钳制到 500:\n%s", out)
	}
}

// 日语/韩语专用家族位于系统原家族之前; 覆写只改专用家族, 不改共享 TTC 的系统家族.
func TestApplyWghtModeJapaneseAndKorean(t *testing.T) {
	xml := "<familyset>\n" +
		"    <family lang=\"ja\">\n        <font weight=\"400\" style=\"normal\">FontMM-Ja-Regular.ttf</font>\n    </family>\n" +
		"    <family lang=\"ja\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		"    <family lang=\"ko\">\n        <font weight=\"400\" style=\"normal\">FontMM-Ko-Regular.ttf</font>\n    </family>\n" +
		"    <family lang=\"ko\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		"</familyset>\n"

	out := ApplyWghtMode(xml, 2, 150, 700, nil)
	if strings.Contains(out, `postScriptName=""`) {
		t.Errorf("无 postScriptName 的家族不应生成空属性:\n%s", out)
	}
	if strings.Count(out, `>FontMM-Ja-Regular.ttf`) == 0 || strings.Count(out, `>FontMM-Ko-Regular.ttf`) == 0 {
		t.Errorf("日语/韩语专用家族未被覆写:\n%s", out)
	}
	if strings.Count(out, `stylevalue="233"`) != 2 {
		t.Errorf("日语/韩语家族各应有 1 处平均分配轴值 233, 实际 %d:\n%s", strings.Count(out, `stylevalue="233"`), out)
	}
	if strings.Count(out, `fallbackFor="serif"`) != 2 {
		t.Errorf("日语/韩语家族各应保留 serif fallback, 实际 %d:\n%s", strings.Count(out, `fallbackFor="serif"`), out)
	}
	if strings.Count(out, ">NotoSansCJK-Regular.ttc</font>") != 2 {
		t.Errorf("系统原日语/韩语家族应保持不变:\n%s", out)
	}
}

// 旧模板没有专用日/韩家族时, 字重覆写不能误改引用共享 TTC 的系统家族.
func TestApplyWghtModeIgnoresSystemJapaneseWithoutUserFamily(t *testing.T) {
	xml := "<familyset>\n" +
		"    <family lang=\"ja\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		"    <family lang=\"ko\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		"</familyset>\n"
	if out := ApplyWghtMode(xml, 2, 150, 700, nil); out != xml {
		t.Errorf("缺少 FontMM 专用家族时不应改系统日韩字体:\n%s", out)
	}
}

// 日语/韩语多字重只映射到各自的 FontMM 文件, 400 复用 Regular.
func TestApplyMultiJapaneseAndKorean(t *testing.T) {
	userFamily := func(lang, file string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "    <family lang=%q>\n", lang)
		for _, w := range Weights {
			fmt.Fprintf(&b, "        <font weight=\"%d\" style=\"normal\">%s</font>\n", w, file)
		}
		b.WriteString("    </family>\n")
		return b.String()
	}
	xml := "<familyset>\n" +
		userFamily("ja", "FontMM-Ja-Regular.ttf") +
		"    <family lang=\"ja\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		userFamily("ko", "FontMM-Ko-Regular.ttf") +
		"    <family lang=\"ko\">\n        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n    </family>\n" +
		"</familyset>\n"
	multi := map[string]*MultiSlotConfig{
		"ja": {SourceSlot: "ja", Available: []int{400, 700}},
		"ko": {SourceSlot: "ko", Available: []int{400, 800}},
	}
	out := ApplyWghtAndMulti(xml, 0, 100, 900, nil, multi, nil)
	for _, want := range []string{
		">FontMM-Ja-Regular.ttf</font>",
		">FontMM-Ja-700.ttf</font>",
		">FontMM-Ko-Regular.ttf</font>",
		">FontMM-Ko-800.ttf</font>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("多字重映射缺失 %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "FontMM-Ja-800.ttf") || strings.Contains(out, "FontMM-Ko-700.ttf") {
		t.Errorf("未选择的字重不应生成文件:\n%s", out)
	}
	if strings.Count(out, ">NotoSansCJK-Regular.ttc</font>") != 2 {
		t.Errorf("系统原日语/韩语家族应保持不变:\n%s", out)
	}
}

// 日语/韩语槽位多字重独立解析, 无字重时保持系统字体而不是回退中文.
func TestResolveMultiConfigsLanguageSlots(t *testing.T) {
	dir := t.TempDir()
	mkfile := func(rel string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mkfile("FONTS/multi/hans/400.ttf")
	mkfile("FONTS/multi/ja/700.ttf")
	mkfile("FONTS/slot-modes.txt") // 下面覆盖成真实内容
	if err := os.WriteFile(filepath.Join(dir, "FONTS/slot-modes.txt"),
		[]byte("hans=multi\nhant=single\nen=single\nja=multi\nko=multi\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := ResolveMultiConfigs(dir)
	if ja := got["ja"]; ja == nil || ja.SourceSlot != "ja" || len(ja.Available) != 1 || ja.Available[0] != 700 {
		t.Fatalf("ja 多字重配置异常: %#v", ja)
	}
	if _, ok := got["ko"]; ok {
		t.Errorf("ko 无多字重字体时不应回退中文: %#v", got["ko"])
	}
	if got["hant"] == nil || got["hant"].SourceSlot != "hans" {
		t.Errorf("繁体未设置时仍应回退简体: %#v", got["hant"])
	}
}

func writeTestFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func followHansTestXML() string {
	return "<familyset>\n" +
		"    <family lang=\"ja\">\n" +
		"        <font weight=\"100\" style=\"normal\">FontMM-Ja-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"100\"/>\n        </font>\n" +
		"        <font weight=\"400\" style=\"normal\">FontMM-Ja-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"400\"/>\n        </font>\n" +
		"        <font weight=\"700\" style=\"normal\">FontMM-Ja-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"700\"/>\n        </font>\n" +
		"    </family>\n" +
		"    <family lang=\"ja\">\n" +
		"        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n" +
		"    </family>\n" +
		"    <family lang=\"ko\">\n" +
		"        <font weight=\"400\" style=\"normal\">FontMM-Ko-Regular.ttf\n" +
		"            <axis tag=\"wght\" stylevalue=\"400\"/>\n        </font>\n" +
		"    </family>\n" +
		"    <family lang=\"ko\">\n" +
		"        <font weight=\"400\" style=\"normal\">NotoSansCJK-Regular.ttc</font>\n" +
		"    </family>\n" +
		"</familyset>\n"
}

// 开启日韩跟随简体: 单字体模式下日/韩未配置时改用简体字体文件, mode 0 也需生效
func TestFollowHansSingleMode(t *testing.T) {
	dir := t.TempDir()
	xmlData := followHansTestXML()
	writeTestFile(t, dir, SourceXMLRel, xmlData)
	writeTestFile(t, dir, BackupXMLRel, xmlData)
	writeTestFile(t, dir, "FONTS/hans.ttf", "hans")
	writeTestFile(t, dir, "FONTS/ja-ko-follow.txt", "1\n")

	if _, err := ApplyToDir(dir, 0, 100, 900, nil, false); err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	out := string(got)
	if strings.Contains(out, "FontMM-Ja-Regular.ttf") || strings.Contains(out, "FontMM-Ko-Regular.ttf") {
		t.Errorf("跟随简体后不应再引用 FontMM-Ja/Ko 字体:\n%s", out)
	}
	// ja: 100/400/serif/700 + ko: 400/serif
	if strings.Count(out, "SysSans-Hans-Regular.ttf") != 6 {
		t.Errorf("ja 与 ko 应全部指向简体字体:\n%s", out)
	}
	if strings.Count(out, "NotoSansCJK-Regular.ttc") != 2 {
		t.Errorf("系统原日/韩字体家族应保持不变:\n%s", out)
	}

	// 关闭跟随后恢复原 XML (mode 0 不处理)
	writeTestFile(t, dir, "FONTS/ja-ko-follow.txt", "0\n")
	if _, err := ApplyToDir(dir, 0, 100, 900, nil, false); err != nil {
		t.Fatalf("ApplyToDir(follow off): %v", err)
	}
	got, _ = os.ReadFile(filepath.Join(dir, SourceXMLRel))
	if string(got) != xmlData {
		t.Errorf("关闭跟随后未恢复原始 XML:\n%s", got)
	}
}

// 开启日韩跟随简体: 简体多字重时日/韩引用简体的多字重文件
func TestFollowHansMultiMode(t *testing.T) {
	dir := t.TempDir()
	xmlData := followHansTestXML()
	writeTestFile(t, dir, SourceXMLRel, xmlData)
	writeTestFile(t, dir, BackupXMLRel, xmlData)
	writeTestFile(t, dir, "FONTS/ja-ko-follow.txt", "1\n")
	writeTestFile(t, dir, "FONTS/slot-modes.txt", "hans=multi\nja=single\nko=multi\n")
	writeTestFile(t, dir, "FONTS/multi/hans/400.ttf", "400")
	writeTestFile(t, dir, "FONTS/multi/hans/700.ttf", "700")

	slotMulti := ResolveMultiConfigs(dir)
	for _, slot := range []string{"ja", "ko"} {
		m := slotMulti[slot]
		if m == nil || m.SourceSlot != "hans" || len(m.Available) != 2 || m.Available[0] != 400 || m.Available[1] != 700 {
			t.Errorf("%s 应跟随简体多字重: %+v", slot, m)
		}
	}
	if _, err := ApplyToDir(dir, 0, 100, 900, nil, false); err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	out := string(got)
	if strings.Contains(out, "FontMM-Ja-Regular.ttf") || strings.Contains(out, "FontMM-Ko-Regular.ttf") {
		t.Errorf("跟随简体后不应再引用 FontMM-Ja/Ko 字体:\n%s", out)
	}
	for _, want := range []string{
		`<font weight="100" style="normal">SysSans-Hans-Regular.ttf</font>`,
		`<font weight="700" style="normal">FontMM-Hans-700.ttf</font>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("多字重跟随映射缺失 %s:\n%s", want, out)
		}
	}
	if strings.Count(out, "NotoSansCJK-Regular.ttc") != 2 {
		t.Errorf("系统原日/韩字体家族应保持不变:\n%s", out)
	}
}

// 日/韩自身已配置字体时不受跟随开关影响
func TestFollowHansSkipsConfiguredSlot(t *testing.T) {
	dir := t.TempDir()
	xmlData := followHansTestXML()
	writeTestFile(t, dir, SourceXMLRel, xmlData)
	writeTestFile(t, dir, BackupXMLRel, xmlData)
	writeTestFile(t, dir, "FONTS/hans.ttf", "hans")
	writeTestFile(t, dir, "FONTS/ja.ttf", "ja")
	writeTestFile(t, dir, "FONTS/ja-ko-follow.txt", "1\n")

	followSlots := ResolveFollowSlots(dir)
	if followSlots["ja"] {
		t.Errorf("已配置的 ja 不应跟随简体: %v", followSlots)
	}
	if !followSlots["ko"] {
		t.Errorf("未配置的 ko 应跟随简体: %v", followSlots)
	}
	if _, err := ApplyToDir(dir, 0, 100, 900, nil, false); err != nil {
		t.Fatalf("ApplyToDir: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, SourceXMLRel))
	out := string(got)
	if !strings.Contains(out, "<family lang=\"ja\">\n        <font weight=\"100\" style=\"normal\">FontMM-Ja-Regular.ttf") {
		t.Errorf("已配置的 ja 家族不应被改写:\n%s", out)
	}
	if strings.Contains(out, "FontMM-Ko-Regular.ttf") {
		t.Errorf("未配置的 ko 应跟随简体:\n%s", out)
	}
}
