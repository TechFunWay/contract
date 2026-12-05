package contract

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// 中文大写金额。与前端 web/src/utils/cny-money.ts 的 amountToCnyUppercase
// 算法完全一致（前端用于填写页即时预览，本函数用于服务端渲染表格合计行），
// 两边必须同步改，否则预览与服务端快照会对不上。

var cnyDigits = []string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}

var cnySmallUnits = []string{"", "拾", "佰", "仟"}

var cnyBigUnits = []string{"", "万", "亿", "兆"}

// cnyAmountRe 校验纯数字金额（已去掉千分位与货币符号）。
var cnyAmountRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// cnyStripRe 去掉千分位逗号、空白与货币单位。
var cnyStripRe = regexp.MustCompile(`[,，\s￥¥元]`)

// sectionToCn 把 0 ≤ n < 10000 的一段数字转成中文大写。
func sectionToCn(n int) string {
	rest := n
	out := ""
	unit := 0
	pendingZero := false
	for rest > 0 {
		d := rest % 10
		if d == 0 {
			if out != "" {
				pendingZero = true
			}
		} else {
			if pendingZero {
				out = cnyDigits[0] + out
				pendingZero = false
			}
			out = cnyDigits[d] + cnySmallUnits[unit] + out
		}
		rest = rest / 10
		unit++
	}
	return out
}

// intToCn 把正整数转成中文大写，按 4 位分节（个/万/亿/兆），段间不足四位补「零」。
func intToCn(n int) string {
	if n == 0 {
		return cnyDigits[0]
	}
	var groups []int
	rest := n
	for rest > 0 {
		groups = append(groups, rest%10000)
		rest = rest / 10000
	}
	out := ""
	for i := len(groups) - 1; i >= 0; i-- {
		g := groups[i]
		if g == 0 {
			// 中间整段为 0：后面还有非零段时补一个「零」
			if out != "" && !strings.HasSuffix(out, cnyDigits[0]) && hasNonZeroBefore(groups, i) {
				out += cnyDigits[0]
			}
			continue
		}
		// 非首段且该段不足四位：先补「零」再接段值
		if i != len(groups)-1 && out != "" && g < 1000 && !strings.HasSuffix(out, cnyDigits[0]) {
			out += cnyDigits[0]
		}
		out += sectionToCn(g) + cnyBigUnits[i]
	}
	out = multiZeroRe.ReplaceAllString(out, cnyDigits[0])
	out = strings.TrimSuffix(out, cnyDigits[0])
	if out == "" {
		return cnyDigits[0]
	}
	return out
}

// multiZeroRe 折叠连续的「零」。
var multiZeroRe = regexp.MustCompile(`零{2,}`)

// hasNonZeroBefore 判断 groups[0:i] 里是否还有非零段（决定要不要补「零」）。
func hasNonZeroBefore(groups []int, i int) bool {
	for _, x := range groups[:i] {
		if x > 0 {
			return true
		}
	}
	return false
}

// AmountToCnyUppercase 把小写金额转成中文大写。
//
//   - 允许逗号、空格、￥/¥/元 前后缀，超过 2 位小数按四舍五入取到分
//   - 返回示例：100 → 壹佰元整；100.5 → 壹佰元伍角整；100.05 → 壹佰元零伍分
//   - 非法输入、负数或超出可转换范围（≥ 1 兆）返回空串，由调用方决定如何处理
func AmountToCnyUppercase(input string) string {
	raw := cnyStripRe.ReplaceAllString(strings.TrimSpace(input), "")
	if raw == "" || !cnyAmountRe.MatchString(raw) {
		return ""
	}
	num, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(num) || math.IsInf(num, 0) {
		return ""
	}
	cents := int64(math.Round(num * 100))
	if cents <= 0 {
		if cents == 0 {
			return cnyDigits[0] + "元整"
		}
		return ""
	}
	if cents >= 1e16 {
		return ""
	}

	yuan := cents / 100
	jiao := (cents % 100) / 10
	fen := cents % 10
	base := ""
	if yuan > 0 {
		base = intToCn(int(yuan)) + "元"
	}

	if jiao == 0 && fen == 0 {
		return base + "整"
	}
	if jiao == 0 {
		if fen > 0 {
			return base + cnyDigits[0] + cnyDigits[fen] + "分"
		}
		return ""
	}
	if fen == 0 {
		return base + cnyDigits[jiao] + "角整"
	}
	return base + cnyDigits[jiao] + "角" + cnyDigits[fen] + "分"
}
