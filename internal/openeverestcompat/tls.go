// provider-sdk migrate wrote this file. It is yours now: change it, or
// replace its calls by the APIs it uses and delete it.

package openeverestcompat

import oecorev1 "github.com/recharte/openeverest-release-rehearsal/api/v2/core/v1"

// ConnectionTLSMode returns the mode of a ConnectionTLS that refuses plain
// connections when required is true, and no mode, which means
// ConnectionTLSOptional, when it is false, as an unset Required was. It
// replaces ConnectionTLS.Required, which the v1 API made the enum
// ConnectionTLS.Mode.
func ConnectionTLSMode(required bool) oecorev1.ConnectionTLSMode {
	if required {
		return oecorev1.ConnectionTLSRequired
	}
	return ""
}
