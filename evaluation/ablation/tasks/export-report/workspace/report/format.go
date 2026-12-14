package report

import "strconv"

// FormatAmount は金額を3桁ごとにカンマで区切る。
func FormatAmount(n int) string {
    s := strconv.Itoa(n)
    neg := false
    if n < 0 {
        neg = true
        s = s[1:]
    }
    out := ""
    for i, c := range s {
        if i > 0 && (len(s)-i)%3 == 0 {
            out += ","
        }
        out += string(c)
    }
    if neg { return "-" + out }
    return out
}
