package config

import (
	"fmt"
	"net/netip"
	"strings"
)

// normalizeProxies turns a list of addresses and CIDR ranges into CIDR ranges.
func normalizeProxies(values []string) ([]string, error) {
	var prefixes []string
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if addr, err := netip.ParseAddr(v); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(addr.Unmap(), addr.Unmap().BitLen()).String())
			continue
		}
		prefix, err := netip.ParsePrefix(v)
		if err != nil {
			return nil, fmt.Errorf("trusted proxy %q is neither an address nor a CIDR range", v)
		}
		prefixes = append(prefixes, prefix.Masked().String())
	}
	return prefixes, nil
}
