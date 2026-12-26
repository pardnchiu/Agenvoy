package config

import (
	"errors"
	"net/netip"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"
)

func SplitLANAllowlist(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == ';' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
}

func ParseLANAllowlist(list []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(list))
	var errs []error
	for _, one := range list {
		one = strings.TrimSpace(one)
		if addr, err := netip.ParseAddr(one); err == nil && addr.Zone() == "" {
			addr = addr.Unmap()
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(one)
		if err != nil || prefix.Addr().Is4In6() {
			errs = append(errs, msg.New(msg.Invalid, "lan_allowlist", "%q is not an IP or a range such as 192.168.1.0/24", one))
			continue
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, errors.Join(errs...)
}

func NormalizeLANAllowlist(list []string) ([]string, error) {
	prefixes, err := ParseLANAllowlist(list)
	if err != nil {
		return nil, err
	}
	entries := make([]string, 0, len(prefixes))
	seen := make(map[netip.Prefix]bool, len(prefixes))
	for _, prefix := range prefixes {
		if seen[prefix] {
			continue
		}
		seen[prefix] = true
		if prefix.IsSingleIP() {
			entries = append(entries, prefix.Addr().String())
			continue
		}
		entries = append(entries, prefix.String())
	}
	return entries, nil
}
