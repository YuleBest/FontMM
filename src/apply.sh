#!/system/bin/sh
# shellcheck shell=ash
# FontMM apply.sh — 应用字体: 把 FONTS/ 里的字体安装到 system/fonts 并同步 fonts.xml
# 用法: apply.sh [模块目录]   默认 /data/adb/modules/FontMM
# 回退逻辑: hant/en 当前模式未配置时回退到 hans; ja/ko 未配置时保持系统字体; mono/emoji 缺失时恢复系统原字体
MODDIR="${1:-/data/adb/modules/FontMM}"
FONTS_DIR="$MODDIR/FONTS"
SYS_FONT_DIR="$MODDIR/system/fonts"

# 注意: SysFont-Regular.ttf 是 fonts.xml 中 sans-serif 家族第一位的默认字体,
# 作为西文槽位处理 (中文字体自带西文字形, 若同时占用该槽位会覆盖西文字体, issue #6)
hans_fonts='SysSans-Hans-Regular.ttf
SysFont-Static-Regular.ttf
SysFont-Myanmar.ttf
SysFont-Hans-Regular.ttf'
hant_fonts='SysSans-Hant-Regular.ttf
SysFont-Hant-Regular.ttf'
en_fonts='SysSans-En-Regular.ttf
SysFont-Regular.ttf'
ja_fonts='FontMM-Ja-Regular.ttf'
ko_fonts='FontMM-Ko-Regular.ttf'

# 多字重扩展文件 (按需生成, 400 复用上方 Regular 占位; 清单与 native/src/fontmm.cpp 保持一致)
hans_multi_fonts='FontMM-Hans-100.ttf
FontMM-Hans-200.ttf
FontMM-Hans-300.ttf
FontMM-Hans-500.ttf
FontMM-Hans-600.ttf
FontMM-Hans-700.ttf
FontMM-Hans-800.ttf
FontMM-Hans-900.ttf'
hant_multi_fonts='FontMM-Hant-100.ttf
FontMM-Hant-200.ttf
FontMM-Hant-300.ttf
FontMM-Hant-500.ttf
FontMM-Hant-600.ttf
FontMM-Hant-700.ttf
FontMM-Hant-800.ttf
FontMM-Hant-900.ttf'
en_multi_fonts='FontMM-En-100.ttf
FontMM-En-200.ttf
FontMM-En-300.ttf
FontMM-En-500.ttf
FontMM-En-600.ttf
FontMM-En-700.ttf
FontMM-En-800.ttf
FontMM-En-900.ttf'
ja_multi_fonts='FontMM-Ja-100.ttf
FontMM-Ja-200.ttf
FontMM-Ja-300.ttf
FontMM-Ja-500.ttf
FontMM-Ja-600.ttf
FontMM-Ja-700.ttf
FontMM-Ja-800.ttf
FontMM-Ja-900.ttf'
ko_multi_fonts='FontMM-Ko-100.ttf
FontMM-Ko-200.ttf
FontMM-Ko-300.ttf
FontMM-Ko-500.ttf
FontMM-Ko-600.ttf
FontMM-Ko-700.ttf
FontMM-Ko-800.ttf
FontMM-Ko-900.ttf'

ALL_WEIGHTS="100 200 300 400 500 600 700 800 900"

mkdir -p "$SYS_FONT_DIR"

# 当前正在发布的临时文件; 脚本退出时由 trap 清理。
ATOMIC_INSTALL_TMP=""
cleanup_atomic_install_tmp() {
    if [ -n "$ATOMIC_INSTALL_TMP" ]; then
        rm -f "$ATOMIC_INSTALL_TMP"
        ATOMIC_INSTALL_TMP=""
    fi
}
trap cleanup_atomic_install_tmp 0
trap 'cleanup_atomic_install_tmp; exit 1' HUP INT TERM

# 原子安装字体: 先把完整内容写入目标目录内的临时文件, 设置好权限后再 rename。
# 不原地覆盖目标, 避免 NoMount 等共享 page cache/mmap 的 VFS 因 O_TRUNC 触发 SIGBUS
# (issue #27)。目标路径必须位于真实的模块目录, 不能传 /system 下的虚拟路径。
atomic_install() {
    local src="$1" name="$2"
    local dest="$SYS_FONT_DIR/$name"
    local tmp="$SYS_FONT_DIR/.$name.fontmm-tmp.$$"

    if [ -d "$dest" ]; then
        echo "[✗] 替换 $name 失败: 目标路径是目录"
        return 1
    fi
    rm -f "$tmp"
    ATOMIC_INSTALL_TMP="$tmp"
    if ! cp -f "$src" "$tmp"; then
        echo "[✗] 复制 $name 失败"
        cleanup_atomic_install_tmp
        return 1
    fi
    if ! chmod 0644 "$tmp"; then
        echo "[✗] 设置 $name 权限失败"
        cleanup_atomic_install_tmp
        return 1
    fi
    if ! mv -f "$tmp" "$dest"; then
        echo "[✗] 替换 $name 失败"
        cleanup_atomic_install_tmp
        return 1
    fi
    ATOMIC_INSTALL_TMP=""
}

install_from() {
    local src="$1" list="$2" line=""
    while IFS= read -r line; do
        [ -z "$line" ] && continue
        atomic_install "$src" "$line" || exit 1
        echo "[*] 安装: $line"
    done <<EOF
$list
EOF
}

clear_files() {
    local list="$1" line=""
    while IFS= read -r line; do
        [ -z "$line" ] && continue
        rm -f "$SYS_FONT_DIR/$line"
    done <<EOF
$list
EOF
}

# 读取槽位模式 ("single" | "multi"), 缺失时默认 "single"
get_slot_mode() {
    local slot="$1" mode="single" line="" k="" v=""
    if [ -f "$FONTS_DIR/slot-modes.txt" ]; then
        while IFS= read -r line; do
            line="${line%%#*}"
            case "$line" in
            *=*)
                k="${line%%=*}"
                v="${line#*=}"
                k="$(printf '%s' "$k" | tr -d ' \t\r')"
                v="$(printf '%s' "$v" | tr -d ' \t\r')"
                if [ "$k" = "$slot" ] && [ "$v" = "multi" ]; then
                    mode="multi"
                elif [ "$k" = "$slot" ] && [ "$v" = "single" ]; then
                    mode="single"
                fi
                ;;
            esac
        done <"$FONTS_DIR/slot-modes.txt"
    fi
    printf '%s' "$mode"
}

# 列出 FONTS/multi/<slot>/ 中实际存在的字重 (升序空格分隔)
list_multi_weights() {
    local slot="$1" w="" out=""
    for w in $ALL_WEIGHTS; do
        if [ -f "$FONTS_DIR/multi/$slot/$w.ttf" ]; then
            out="${out:+$out }$w"
        fi
    done
    printf '%s' "$out"
}

# 从已选字重列表中挑选最接近 target 的档位 (与 golang/internal/wght/wght.go 一致)
nearest_weight() {
    local avail="$1" target="$2" best="" best_dist=99999 w="" d=0
    for w in $avail; do
        if [ "$w" -ge "$target" ]; then
            d=$((w - target))
        else
            d=$((target - w))
        fi
        if [ -z "$best" ] || [ "$d" -lt "$best_dist" ]; then
            best="$w"
            best_dist="$d"
        elif [ "$d" -eq "$best_dist" ]; then
            if [ "$target" -ge 400 ] && [ "$w" -gt "$best" ]; then
                best="$w"
            elif [ "$target" -lt 400 ] && [ "$w" -lt "$best" ]; then
                best="$w"
            fi
        fi
    done
    printf '%s' "$best"
}

# 执行模块内的原生工具。
# 刷入后 tools/ 下的文件权限是 0644 (KernelSU 解压时不保留 zip 里的执行位),
# 因此不能靠 -x 判断可用性, 而是执行前临时加执行位、执行后立即还原,
# 避免长期留下可执行文件。退出码为工具自身的退出码, 工具缺失返回 127。
run_tool() {
    local tool="$1"
    shift
    [ -f "$tool" ] || return 127
    chmod 0755 "$tool" 2>/dev/null
    "$tool" "$@"
    local rc=$?
    chmod 0644 "$tool" 2>/dev/null
    return "$rc"
}

# 准备英文字体: 含 CJK 字形时裁成纯拉丁子集, 否则原样使用 (issue #10)
# 用法: prepare_english_font <源字体> <子集输出路径>
# 成功 (含子集化) 时返回 0 并写入 <子集输出路径>; 无需处理或工具不可用时返回非 0。
#
# 不做结果缓存: 实测检测与子集化各约 13-21ms (x86; 设备端同量级),
# 每次重算比维护缓存 (失效判断、陈旧文件清理) 更简单可靠。
prepare_english_font() {
    local src="$1"
    local out="$2"
    local tool="$MODDIR/tools/fontmm-subset"

    [ -f "$src" ] || return 1

    # 工具缺失 (旧版本模块升级、文件被删): 跳过, 用原字体
    if [ ! -f "$tool" ]; then
        echo "[-] 未找到字体子集化工具, 跳过英文子集化"
        return 1
    fi

    # 先检测是否含 CJK: 不含则无需处理 (常见情况, 无额外开销)
    # 退出码: 0=不含 CJK, 1=含 CJK, 2=文件无效/读取失败, 126/127=工具无法执行
    run_tool "$tool" -check "$src" >/dev/null 2>&1
    local rc=$?

    if [ "$rc" -eq 0 ]; then
        echo "[-] 英文字体不含 CJK 字形, 无需子集化"
        return 1
    fi
    if [ "$rc" -ne 1 ]; then
        echo "[-] 无法检测字体 (工具返回 $rc), 跳过英文子集化"
        return 1
    fi

    echo "[*] 英文字体含 CJK 字形, 生成拉丁子集..."
    if ! run_tool "$tool" -in "$src" -out "$out" 2>&1; then
        # 子集化失败不阻断安装: 退回原字体, 并提示可能出现的问题
        echo "[!] 子集化失败, 使用原字体 (中文可能被英文字体的字形覆盖)"
        rm -f "$out"
        return 1
    fi

    echo "[✓] 已生成子集, 汉字字形不再覆盖中文字体"
    return 0
}

# 英文槽位未配置时回退到中文，但主 `sans-serif` / `sys-sans-en` 家族会优先命中首个
# 覆盖字形的字体；若把完整中文字体直接装入，会连日语假名/汉字也一起截走。
# 因此回退字体同样先裁成纯拉丁子集，让 ja/ko 等后续语言家族有机会参与匹配。
install_english_fallback() {
    local src="$1"
    rm -f "$EN_SUBSET"
    if prepare_english_font "$src" "$EN_SUBSET"; then
        install_from "$EN_SUBSET" "$en_fonts"
    else
        rm -f "$EN_SUBSET"
        install_from "$src" "$en_fonts"
    fi
}

# 取多字重槽位某一档的实际源文件 (英文优先取 .subset-<w>.ttf)
multi_weight_src() {
    local slot="$1" w="$2" is_en="$3"
    local subset="$FONTS_DIR/multi/en/.subset-$w.ttf"
    if [ "$is_en" -eq 1 ] && [ -f "$subset" ]; then
        printf '%s' "$subset"
    else
        printf '%s' "$FONTS_DIR/multi/$slot/$w.ttf"
    fi
}

# 安装多字重槽位: 400 (或最接近 400) 填充基础占位, 其余已选档位写入 FontMM-<Slot>-<W>.ttf
install_multi_slot() {
    local slot="$1" cap="$2" avail="$3" base_list="$4" multi_list="$5" is_en="$6"
    local w="" reg_w="" src=""

    clear_files "$multi_list"
    if [ "$is_en" -eq 1 ]; then
        rm -f "$FONTS_DIR/multi/en"/.subset-*.ttf
        for w in $avail; do
            echo "[*] 检查英文多字重 $w..."
            if ! prepare_english_font "$FONTS_DIR/multi/en/$w.ttf" "$FONTS_DIR/multi/en/.subset-$w.ttf"; then
                rm -f "$FONTS_DIR/multi/en/.subset-$w.ttf"
            fi
        done
    fi

    reg_w="$(nearest_weight "$avail" 400)"
    src="$(multi_weight_src "$slot" "$reg_w" "$is_en")"
    install_from "$src" "$base_list"

    for w in $avail; do
        [ "$w" -eq 400 ] && continue
        src="$(multi_weight_src "$slot" "$w" "$is_en")"
        atomic_install "$src" "FontMM-${cap}-${w}.ttf" || exit 1
        echo "[*] 安装: FontMM-${cap}-${w}.ttf"
    done
}

HANS_MODE="$(get_slot_mode hans)"
HANT_MODE="$(get_slot_mode hant)"
EN_MODE="$(get_slot_mode en)"
JA_MODE="$(get_slot_mode ja)"
KO_MODE="$(get_slot_mode ko)"
FOLLOW_HANS=0
if [ -f "$FONTS_DIR/ja-ko-follow.txt" ]; then
    follow_raw="$(tr -d ' \t\r\n' <"$FONTS_DIR/ja-ko-follow.txt" 2>/dev/null || true)"
    [ "$follow_raw" = "1" ] && FOLLOW_HANS=1
fi

HANS_AVAIL=""
HANS_EFF_MODE="single"
if [ "$HANS_MODE" = "multi" ]; then
    HANS_AVAIL="$(list_multi_weights hans)"
    if [ -z "$HANS_AVAIL" ]; then
        echo "[✗] 多字重模式下 FONTS/multi/hans/ 中未设置任何字重字体"
        exit 1
    fi
    HANS_EFF_MODE="multi"
else
    [ -f "$FONTS_DIR/hans.ttf" ] || {
        echo "[✗] FONTS/hans.ttf 不存在, 请先在 WebUI 选择字体"
        exit 1
    }
fi

echo "[*] 安装简体字体..."
if [ "$HANS_EFF_MODE" = "multi" ]; then
    install_multi_slot hans Hans "$HANS_AVAIL" "$hans_fonts" "$hans_multi_fonts" 0
else
    clear_files "$hans_multi_fonts"
    install_from "$FONTS_DIR/hans.ttf" "$hans_fonts"
fi

echo "[*] 处理繁体字体..."
HANT_EFF_MODE="single"
HANT_AVAIL=""
if [ "$HANT_MODE" = "multi" ]; then
    HANT_AVAIL="$(list_multi_weights hant)"
    if [ -n "$HANT_AVAIL" ]; then
        HANT_EFF_MODE="multi"
        install_multi_slot hant Hant "$HANT_AVAIL" "$hant_fonts" "$hant_multi_fonts" 0
    else
        echo "[-] 多字重繁体未选字重, 回退使用简体"
        clear_files "$hant_multi_fonts"
        if [ "$HANS_EFF_MODE" = "multi" ]; then
            HANS_REG_W="$(nearest_weight "$HANS_AVAIL" 400)"
            install_from "$FONTS_DIR/multi/hans/$HANS_REG_W.ttf" "$hant_fonts"
        else
            install_from "$FONTS_DIR/hans.ttf" "$hant_fonts"
        fi
    fi
elif [ -f "$FONTS_DIR/hant.ttf" ]; then
    clear_files "$hant_multi_fonts"
    install_from "$FONTS_DIR/hant.ttf" "$hant_fonts"
else
    echo "[-] 未设置繁体, 回退使用简体"
    clear_files "$hant_multi_fonts"
    if [ "$HANS_EFF_MODE" = "multi" ]; then
        HANS_REG_W="$(nearest_weight "$HANS_AVAIL" 400)"
        install_from "$FONTS_DIR/multi/hans/$HANS_REG_W.ttf" "$hant_fonts"
    else
        install_from "$FONTS_DIR/hans.ttf" "$hant_fonts"
    fi
fi

# 英文槽位: 若在单字体或任何多字重下自带 CJK 字形, 需先子集化 (issue #10)
echo "[*] 处理英文&数字..."
EN_SUBSET="$FONTS_DIR/.en-subset.ttf"
EN_SRC="$FONTS_DIR/en.ttf"
EN_EFF_MODE="single"
EN_OWN_SINGLE=0
if [ "$EN_MODE" = "multi" ]; then
    EN_AVAIL="$(list_multi_weights en)"
    if [ -n "$EN_AVAIL" ]; then
        EN_EFF_MODE="multi"
        rm -f "$EN_SUBSET"
        install_multi_slot en En "$EN_AVAIL" "$en_fonts" "$en_multi_fonts" 1
    else
        echo "[-] 多字重英文未选字重, 回退使用简体"
        clear_files "$en_multi_fonts"
        rm -f "$EN_SUBSET" "$FONTS_DIR/multi/en"/.subset-*.ttf
        if [ "$HANS_EFF_MODE" = "multi" ]; then
            HANS_REG_W="$(nearest_weight "$HANS_AVAIL" 400)"
            install_english_fallback "$FONTS_DIR/multi/hans/$HANS_REG_W.ttf"
        else
            install_english_fallback "$FONTS_DIR/hans.ttf"
        fi
    fi
elif [ -f "$FONTS_DIR/en.ttf" ]; then
    EN_OWN_SINGLE=1
    clear_files "$en_multi_fonts"
    rm -f "$FONTS_DIR/multi/en"/.subset-*.ttf
    if prepare_english_font "$FONTS_DIR/en.ttf" "$EN_SUBSET"; then
        EN_SRC="$EN_SUBSET"
    else
        rm -f "$EN_SUBSET"
    fi
    install_from "$EN_SRC" "$en_fonts"
else
    echo "[-] 未设置英文, 回退使用简体"
    clear_files "$en_multi_fonts"
    rm -f "$EN_SUBSET" "$FONTS_DIR/multi/en"/.subset-*.ttf
    if [ "$HANS_EFF_MODE" = "multi" ]; then
        HANS_REG_W="$(nearest_weight "$HANS_AVAIL" 400)"
        install_english_fallback "$FONTS_DIR/multi/hans/$HANS_REG_W.ttf"
    else
        install_english_fallback "$FONTS_DIR/hans.ttf"
    fi
fi

echo "[*] 处理日语字体..."
JA_AVAIL=""
JA_EFF_MODE="single"
if [ "$JA_MODE" = "multi" ]; then
    JA_AVAIL="$(list_multi_weights ja)"
    if [ -n "$JA_AVAIL" ]; then
        JA_EFF_MODE="multi"
        install_multi_slot ja Ja "$JA_AVAIL" "$ja_fonts" "$ja_multi_fonts" 0
    else
        [ "$FOLLOW_HANS" -eq 1 ] && echo "[-] 多字重日语未选字重, 跟随简体中文" || echo "[-] 多字重日语未选字重, 保持系统日语字体"
        clear_files "$ja_multi_fonts"
        clear_files "$ja_fonts"
    fi
elif [ -f "$FONTS_DIR/ja.ttf" ]; then
    clear_files "$ja_multi_fonts"
    install_from "$FONTS_DIR/ja.ttf" "$ja_fonts"
else
    [ "$FOLLOW_HANS" -eq 1 ] && echo "[-] 未设置日语, 跟随简体中文" || echo "[-] 未设置日语, 保持系统日语字体"
    clear_files "$ja_multi_fonts"
    clear_files "$ja_fonts"
fi

echo "[*] 处理韩语字体..."
KO_AVAIL=""
KO_EFF_MODE="single"
if [ "$KO_MODE" = "multi" ]; then
    KO_AVAIL="$(list_multi_weights ko)"
    if [ -n "$KO_AVAIL" ]; then
        KO_EFF_MODE="multi"
        install_multi_slot ko Ko "$KO_AVAIL" "$ko_fonts" "$ko_multi_fonts" 0
    else
        [ "$FOLLOW_HANS" -eq 1 ] && echo "[-] 多字重韩语未选字重, 跟随简体中文" || echo "[-] 多字重韩语未选字重, 保持系统韩语字体"
        clear_files "$ko_multi_fonts"
        clear_files "$ko_fonts"
    fi
elif [ -f "$FONTS_DIR/ko.ttf" ]; then
    clear_files "$ko_multi_fonts"
    install_from "$FONTS_DIR/ko.ttf" "$ko_fonts"
else
    [ "$FOLLOW_HANS" -eq 1 ] && echo "[-] 未设置韩语, 跟随简体中文" || echo "[-] 未设置韩语, 保持系统韩语字体"
    clear_files "$ko_multi_fonts"
    clear_files "$ko_fonts"
fi

echo "[*] 处理等宽字体..."
if [ -f "$FONTS_DIR/mono.ttf" ]; then
    # 直接替换系统等宽字体 DroidSansMono.ttf (overlay 生效)
    install_from "$FONTS_DIR/mono.ttf" 'DroidSansMono.ttf'
else
    echo "[-] 未设置等宽字体, 恢复系统等宽字体"
    rm -f "$SYS_FONT_DIR/DroidSansMono.ttf"
fi

echo "[*] 处理 Emoji 字体..."
if [ -f "$FONTS_DIR/emoji.ttf" ]; then
    # 首次设置前备份模块内嵌的补充字库 NotoColorEmoji.ttf, 供清除时恢复
    if [ -f "$SYS_FONT_DIR/NotoColorEmoji.ttf" ] && [ ! -f "$MODDIR/backup/NotoColorEmoji.ttf" ]; then
        mkdir -p "$MODDIR/backup"
        cp -f "$SYS_FONT_DIR/NotoColorEmoji.ttf" "$MODDIR/backup/NotoColorEmoji.ttf"
    fi
    # 直接替换系统 emoji 字体 NotoColorEmoji.ttf (overlay 生效)
    install_from "$FONTS_DIR/emoji.ttf" 'NotoColorEmoji.ttf'
else
    echo "[-] 未设置 Emoji 字体, 恢复默认"
    if [ -f "$MODDIR/backup/NotoColorEmoji.ttf" ]; then
        atomic_install "$MODDIR/backup/NotoColorEmoji.ttf" "NotoColorEmoji.ttf" || exit 1
    fi
fi

# 首次修改 XML 前备份纯净 fonts.xml, 供后续 single <-> multi 切换还原
if [ -f "$MODDIR/system/etc/fonts.xml" ] && [ ! -f "$MODDIR/backup/fonts.xml" ]; then
    mkdir -p "$MODDIR/backup"
    cp -f "$MODDIR/system/etc/fonts.xml" "$MODDIR/backup/fonts.xml"
fi

# 同步字重映射与多字重 XML 配置 (同时处理单字体 wght 覆写与多字重静态映射)
echo "[*] 同步字体配置 XML..."
WGHT_MODE=0
if [ -f "$FONTS_DIR/wght-mode.txt" ]; then
    raw_mode="$(tr -d ' \t\r\n' <"$FONTS_DIR/wght-mode.txt" 2>/dev/null || true)"
    case "$raw_mode" in
    1 | 2 | 3) WGHT_MODE="$raw_mode" ;;
    esac
fi

WGHT_MIN=100
WGHT_MAX=900
if [ "$WGHT_MODE" -ne 0 ] && [ -f "$MODDIR/tools/wght-range.sh" ]; then
    best_span=99999
    single_candidates=""
    [ "$HANS_EFF_MODE" = "single" ] && single_candidates="$FONTS_DIR/hans.ttf"
    if [ "$HANT_EFF_MODE" = "single" ] && [ -f "$FONTS_DIR/hant.ttf" ]; then
        single_candidates="${single_candidates:+$single_candidates
}$FONTS_DIR/hant.ttf"
    fi
    if [ "$EN_EFF_MODE" = "single" ] && [ "$EN_OWN_SINGLE" -eq 1 ]; then
        single_candidates="${single_candidates:+$single_candidates
}$EN_SRC"
    fi
    if [ "$JA_MODE" = "single" ] && [ -f "$FONTS_DIR/ja.ttf" ]; then
        single_candidates="${single_candidates:+$single_candidates
}$FONTS_DIR/ja.ttf"
    fi
    if [ "$KO_MODE" = "single" ] && [ -f "$FONTS_DIR/ko.ttf" ]; then
        single_candidates="${single_candidates:+$single_candidates
}$FONTS_DIR/ko.ttf"
    fi
    while IFS= read -r cand; do
        [ -z "$cand" ] && continue
        [ -f "$cand" ] || continue
        rng="$(sh "$MODDIR/tools/wght-range.sh" "$cand" 2>/dev/null || true)"
        if [ -n "$rng" ]; then
            cmin="${rng%% *}"
            cmax="${rng#* }"
            cspan=$((cmax - cmin))
            if [ "$cspan" -lt "$best_span" ]; then
                best_span="$cspan"
                WGHT_MIN="$cmin"
                WGHT_MAX="$cmax"
            fi
        fi
    done <<EOF
$single_candidates
EOF
fi

WGHT_BIN="$MODDIR/tools/fontmm-wght"
if [ -f "$WGHT_BIN" ]; then
    if [ "$WGHT_MODE" -eq 3 ] && [ -f "$FONTS_DIR/wght-map.txt" ]; then
        run_tool "$WGHT_BIN" -mode "$WGHT_MODE" -min "$WGHT_MIN" -max "$WGHT_MAX" -map "$FONTS_DIR/wght-map.txt" -xml-dir "$MODDIR" -sync >"$FONTS_DIR/wght-apply.log" 2>&1
        wght_rc=$?
    else
        [ "$WGHT_MODE" -eq 3 ] && WGHT_MODE=0
        run_tool "$WGHT_BIN" -mode "$WGHT_MODE" -min "$WGHT_MIN" -max "$WGHT_MAX" -xml-dir "$MODDIR" -sync >"$FONTS_DIR/wght-apply.log" 2>&1
        wght_rc=$?
    fi
    if [ "$wght_rc" -eq 0 ]; then
        echo "[✓] 字体配置 XML 同步完成"
    else
        echo "[✗] 字体配置 XML 同步失败:"
        cat "$FONTS_DIR/wght-apply.log" 2>/dev/null || true
        exit 1
    fi
else
    echo "[!] 未找到 fontmm-wght, 跳过字体配置同步"
    if [ "$HANS_EFF_MODE" = "multi" ] || [ "$HANT_EFF_MODE" = "multi" ] || [ "$EN_EFF_MODE" = "multi" ] ||
        [ "$JA_EFF_MODE" = "multi" ] || [ "$KO_EFF_MODE" = "multi" ]; then
        echo "[✗] 多字重模式依赖 fontmm-wght 更新字体配置, 请重新刷入完整模块"
        exit 1
    fi
fi

echo "[*] 全部完成, 重启后生效"
