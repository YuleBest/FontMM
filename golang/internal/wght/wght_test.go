package wght

import (
	"fmt"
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
