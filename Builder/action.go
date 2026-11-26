package builder

import (
	"fmt"
	"strconv"
	"strings"
)

// rewriteAction substitutes yacc value references only in executable code.
func rewriteAction(code, self string, values, names []string, typedSelfPrefix, typedValueFormat string, prior ...func(int, string) (string, error)) (string, error) {
	var out strings.Builder
	resolvePrior := func(n int, tag string) (string, error) {
		if len(prior) == 0 {
			return "", fmt.Errorf("semantic value reference %d is not supported", n)
		}
		return prior[0](n, tag)
	}
	for i := 0; i < len(code); {
		if i+1 < len(code) && code[i] == '/' && (code[i+1] == '/' || code[i+1] == '*') {
			end := i + 2
			if code[i+1] == '/' {
				for end < len(code) && code[end] != '\n' {
					end++
				}
			} else {
				for end+1 < len(code) && code[end:end+2] != "*/" {
					end++
				}
				if end+1 < len(code) {
					end += 2
				} else {
					end = len(code)
				}
			}
			out.WriteString(code[i:end])
			i = end
			continue
		}
		if code[i] == '\'' || code[i] == '"' || code[i] == '`' {
			quote := code[i]
			end := i + 1
			for end < len(code) {
				if code[end] == '\\' && quote != '`' {
					end += 2
					continue
				}
				if code[end] == quote {
					end++
					break
				}
				end++
			}
			if end > len(code) {
				end = len(code)
			}
			out.WriteString(code[i:end])
			i = end
			continue
		}
		if code[i] == '$' && i+1 < len(code) {
			if code[i+1] == '<' {
				endTag := strings.IndexByte(code[i+2:], '>')
				if endTag < 0 {
					return "", fmt.Errorf("unterminated semantic value tag")
				}
				endTag += i + 2
				tag := code[i+2 : endTag]
				if tag == "" {
					return "", fmt.Errorf("empty semantic value tag")
				}
				for _, r := range tag {
					if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
						return "", fmt.Errorf("invalid semantic value tag %q", tag)
					}
				}
				if endTag+1 >= len(code) {
					return "", fmt.Errorf("missing semantic value reference after <%s>", tag)
				}
				if code[endTag+1] == '$' {
					out.WriteString(typedSelfPrefix + tag)
					i = endTag + 2
					continue
				}
				end := endTag + 1
				if code[end] == '-' {
					end++
				}
				digitsStart := end
				for end < len(code) && code[end] >= '0' && code[end] <= '9' {
					end++
				}
				if end == digitsStart && digitsStart > endTag+1 {
					return "", fmt.Errorf("invalid semantic value reference %s", code[i:end])
				}
				if end == endTag+1 {
					n, namedEnd, err := namedReference(code, endTag+1, names)
					if err != nil {
						return "", err
					}
					out.WriteString(fmt.Sprintf(typedValueFormat, n, tag))
					i = namedEnd
					continue
				}
				n, err := strconv.Atoi(code[endTag+1 : end])
				if err != nil || n > len(values) {
					return "", fmt.Errorf("invalid semantic value reference %s", code[i:end])
				}
				if n <= 0 {
					replacement, err := resolvePrior(n, tag)
					if err != nil {
						return "", err
					}
					out.WriteString(replacement)
				} else {
					out.WriteString(fmt.Sprintf(typedValueFormat, n-1, tag))
				}
				i = end
				continue
			}
			if code[i+1] == '$' {
				out.WriteString(self)
				i += 2
				continue
			}
			end := i + 1
			if code[end] == '-' {
				end++
			}
			digitsStart := end
			for end < len(code) && code[end] >= '0' && code[end] <= '9' {
				end++
			}
			if end == digitsStart && digitsStart > i+1 {
				return "", fmt.Errorf("invalid semantic value reference %s", code[i:end])
			}
			if end > i+1 {
				n, err := strconv.Atoi(code[i+1 : end])
				if err != nil || n > len(values) {
					return "", fmt.Errorf("invalid semantic value reference %s", code[i:end])
				}
				if n <= 0 {
					replacement, err := resolvePrior(n, "")
					if err != nil {
						return "", err
					}
					out.WriteString(replacement)
				} else {
					out.WriteString(values[n-1])
				}
				i = end
				continue
			}
			if isNameStart(code[i+1]) {
				n, namedEnd, err := namedReference(code, i+1, names)
				if err != nil {
					return "", err
				}
				out.WriteString(values[n])
				i = namedEnd
				continue
			}
		}
		out.WriteByte(code[i])
		i++
	}
	return out.String(), nil
}

func isNameStart(c byte) bool    { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isNameContinue(c byte) bool { return isNameStart(c) || c >= '0' && c <= '9' }

func namedReference(code string, start int, names []string) (int, int, error) {
	if start >= len(code) || !isNameStart(code[start]) {
		return 0, start, fmt.Errorf("missing semantic value name")
	}
	end := start + 1
	for end < len(code) && isNameContinue(code[end]) {
		end++
	}
	name := code[start:end]
	occurrence := 1
	if end < len(code) && code[end] == '@' {
		end++
		numberStart := end
		for end < len(code) && code[end] >= '0' && code[end] <= '9' {
			end++
		}
		if numberStart == end {
			return 0, end, fmt.Errorf("missing occurrence number for $%s", name)
		}
		n, err := strconv.Atoi(code[numberStart:end])
		if err != nil || n < 1 {
			return 0, end, fmt.Errorf("invalid occurrence number for $%s", name)
		}
		occurrence = n
	}
	for i, candidate := range names {
		if candidate == name {
			occurrence--
			if occurrence == 0 {
				return i, end, nil
			}
		}
	}
	return 0, end, fmt.Errorf("semantic value %s is not present in rule", code[start:end])
}
