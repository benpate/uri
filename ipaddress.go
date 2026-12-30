package uri

import (
	"net"
	"strings"
)

// IsValidIPAddress checks if the given string is a valid IP address (either IPv4 or IPv6).
func IsValidIPAddress(ip string) bool {
	return net.ParseIP(ip) != nil
}

// NotValidIPAddress checks if the given string is NOT a valid IP address.
func NotValidIPAddress(ip string) bool {
	return !IsValidIPAddress(ip)
}

// IsValidIP4Address checks if the given string is a valid IPv4 address.
func IsValidIP4Address(ip string) bool {
	return net.ParseIP(ip) != nil && strings.Count(ip, ":") < 2
}

// NotValidIP4Address checks if the given string is NOT a valid IPv4 address.
func NotValidIP4Address(ip string) bool {
	return !IsValidIP4Address(ip)
}

// IsValidIP6Address checks if the given string is a valid IPv6 address.
func IsValidIP6Address(ip string) bool {
	return net.ParseIP(ip) != nil && strings.Count(ip, ":") >= 2
}

// NotValidIP6Address checks if the given string is NOT a valid IPv6 address.
func NotValidIP6Address(ip string) bool {
	return !IsValidIP6Address(ip)
}
