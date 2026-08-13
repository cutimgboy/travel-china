package httpsecurity

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var ErrRequestSource = errors.New("admin request source rejected")

type SourceValidator struct {
	origin   string
	scheme   string
	hostPort string
}

func (v SourceValidator) Scheme() string { return v.scheme }

func NewSourceValidator(publicOrigin string) (SourceValidator, error) {
	canonicalOrigin, err := CanonicalOrigin(publicOrigin)
	if err != nil {
		return SourceValidator{}, errors.New("invalid admin public origin")
	}
	parsed, _ := url.Parse(canonicalOrigin)
	canonical, err := canonicalHostPort(parsed.Host, parsed.Scheme)
	if err != nil {
		return SourceValidator{}, errors.New("invalid admin public origin")
	}
	return SourceValidator{origin: canonicalOrigin, scheme: parsed.Scheme, hostPort: canonical}, nil
}

// CanonicalOrigin accepts the reviewed canonical Origin classes. In
// particular, default ports are absent, IP literals use their canonical
// textual form, and numeric/hexadecimal IPv4-like aliases are rejected.
func CanonicalOrigin(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() == false || parsed.Opaque != "" || parsed.User != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("invalid origin")
	}
	hostname := parsed.Hostname()
	if hostname == "" || strings.Contains(hostname, "*") {
		return "", errors.New("invalid origin host")
	}
	canonicalHostname := strings.ToLower(hostname)
	if strings.Contains(hostname, ":") {
		ip := net.ParseIP(hostname)
		if ip == nil {
			return "", errors.New("invalid IPv6 origin host")
		}
		canonicalHostname = canonicalIPv6(ip)
	} else if ip := net.ParseIP(hostname); ip != nil {
		canonicalHostname = ip.String()
	} else if numericIPv4Like(hostname) {
		return "", errors.New("invalid IPv4 origin host")
	}
	canonicalHost := canonicalHostname
	if strings.Contains(canonicalHostname, ":") {
		canonicalHost = "[" + canonicalHostname + "]"
	}
	if port := parsed.Port(); port != "" {
		numericPort, err := parseCanonicalPort(port)
		if err != nil || numericPort == defaultOriginPort(parsed.Scheme) {
			return "", errors.New("invalid origin port")
		}
		canonicalHost = net.JoinHostPort(canonicalHostname, port)
	}
	canonical := parsed.Scheme + "://" + canonicalHost
	if raw != canonical {
		return "", errors.New("noncanonical origin")
	}
	return canonical, nil
}

func (v SourceValidator) Validate(request *http.Request) error {
	target, err := canonicalHostPort(request.Host, v.scheme)
	if err != nil || target != v.hostPort {
		return ErrRequestSource
	}
	if values := request.Header.Values("Sec-Fetch-Site"); len(values) > 1 {
		return ErrRequestSource
	} else if len(values) == 1 {
		switch strings.ToLower(strings.TrimSpace(values[0])) {
		case "same-origin", "same-site", "none":
		case "cross-site":
			return ErrRequestSource
		default:
			return ErrRequestSource
		}
	}
	if safeMethod(request.Method) {
		return nil
	}
	origins := request.Header.Values("Origin")
	if len(origins) > 1 {
		return ErrRequestSource
	}
	if len(origins) == 1 {
		if origins[0] != v.origin {
			return ErrRequestSource
		}
		return nil
	}
	referers := request.Header.Values("Referer")
	if len(referers) != 1 {
		return ErrRequestSource
	}
	referer, err := url.Parse(referers[0])
	if err != nil || referer.Scheme != v.scheme {
		return ErrRequestSource
	}
	hostPort, err := canonicalHostPort(referer.Host, referer.Scheme)
	if err != nil || hostPort != v.hostPort || referer.User != nil {
		return ErrRequestSource
	}
	return nil
}

func safeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func canonicalHostPort(value, scheme string) (string, error) {
	if value == "" || strings.ContainsAny(value, " /\\") {
		return "", errors.New("invalid host")
	}
	host := value
	port := ""
	if parsedHost, parsedPort, err := net.SplitHostPort(value); err == nil {
		host, port = parsedHost, parsedPort
	} else if strings.Count(value, ":") > 1 {
		if ip := net.ParseIP(strings.Trim(value, "[]")); ip == nil {
			return "", errors.New("invalid host")
		}
		host = strings.Trim(value, "[]")
	}
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return strings.ToLower(net.JoinHostPort(host, port)), nil
}

func parseCanonicalPort(port string) (int, error) {
	value := 0
	for _, digit := range port {
		if digit < '0' || digit > '9' {
			return 0, errors.New("invalid port")
		}
		value = value*10 + int(digit-'0')
	}
	if value < 1 || value > 65535 || port != strconv.Itoa(value) {
		return 0, errors.New("invalid port")
	}
	return value, nil
}

func defaultOriginPort(scheme string) int {
	if scheme == "https" {
		return 443
	}
	return 80
}

func numericIPv4Like(hostname string) bool {
	if hostname == "" {
		return false
	}
	decimalAndDots := true
	for _, character := range hostname {
		if (character < '0' || character > '9') && character != '.' {
			decimalAndDots = false
			break
		}
	}
	if decimalAndDots {
		return true
	}
	for _, part := range strings.Split(hostname, ".") {
		if part == "" {
			return false
		}
		digits := part
		base := byte(10)
		if len(part) > 2 && part[0] == '0' && (part[1] == 'x' || part[1] == 'X') {
			digits = part[2:]
			base = 16
		}
		for index := range digits {
			character := digits[index]
			decimal := character >= '0' && character <= '9'
			hexadecimal := base == 16 && ((character >= 'a' && character <= 'f') || (character >= 'A' && character <= 'F'))
			if !decimal && !hexadecimal {
				return false
			}
		}
	}
	return true
}

func canonicalIPv6(ip net.IP) string {
	bytes := ip.To16()
	groups := make([]string, 8)
	longestStart, longestLength := -1, 0
	for index := range groups {
		value := uint16(bytes[index*2])<<8 | uint16(bytes[index*2+1])
		groups[index] = strconv.FormatUint(uint64(value), 16)
		if value != 0 {
			continue
		}
		end := index + 1
		for end < len(groups) && bytes[end*2] == 0 && bytes[end*2+1] == 0 {
			end++
		}
		if length := end - index; length >= 2 && length > longestLength {
			longestStart, longestLength = index, length
		}
	}
	if longestStart < 0 {
		return strings.Join(groups, ":")
	}
	left := strings.Join(groups[:longestStart], ":")
	right := strings.Join(groups[longestStart+longestLength:], ":")
	if left == "" {
		return "::" + right
	}
	if right == "" {
		return left + "::"
	}
	return left + "::" + right
}
