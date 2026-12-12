// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package badge

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// BadgeURL returns the absolute URL of a badge path.
//
// The public badge is served by the Minder HTTP server. By default the URL is
// derived from the configured gRPC host (they share a host in hosted
// deployments); the --base-url flag overrides it, which is useful when the
// HTTP server runs on a different address, as in local development.
func BadgeURL(path string) string {
	if base := strings.TrimSuffix(viper.GetString("base-url"), "/"); base != "" {
		return base + path
	}

	scheme := "https"
	if viper.GetBool("grpc_server.insecure") {
		scheme = "http"
	}

	host := viper.GetString("grpc_server.host")
	port := viper.GetInt("grpc_server.port")
	if port != 0 && !isDefaultPort(scheme, port) {
		host = net.JoinHostPort(host, strconv.Itoa(port))
	}

	return fmt.Sprintf("%s://%s%s", scheme, host, path)
}

// isDefaultPort reports whether the port is the default for the scheme.
func isDefaultPort(scheme string, port int) bool {
	return (scheme == "https" && port == 443) || (scheme == "http" && port == 80)
}
