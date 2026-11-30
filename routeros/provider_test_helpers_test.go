package routeros

import "testing"

func TestTransportURL(t *testing.T) {
	for _, tc := range []struct{ name, source, scheme, port, want string }{
		{"REST forwarded port", "apis://127.0.0.1:18729", "https", "18443", "https://127.0.0.1:18443"},
		{"API forwarded port", "https://127.0.0.1:18443", "apis", "18729", "apis://127.0.0.1:18729"},
		{"plain API", "https://router.test", "api", "18728", "api://router.test:18728"},
		{"existing REST port", "https://router.test:8443", "https", "", "https://router.test:8443"},
		{"default API port", "https://router.test:8443", "apis", "", "apis://router.test"},
		{"bare hostname", "router.test", "https", "", "https://router.test"},
		{"IPv6", "https://[::1]:8443", "apis", "18729", "apis://[::1]:18729"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ROS_HOSTURL", tc.source)
			for _, name := range []string{"ROS_API_PORT", "ROS_API_PLAIN_PORT", "ROS_REST_PORT"} {
				t.Setenv(name, "")
			}
			env := map[string]string{"apis": "ROS_API_PORT", "api": "ROS_API_PLAIN_PORT", "https": "ROS_REST_PORT"}[tc.scheme]
			t.Setenv(env, tc.port)
			if got := testTransportURL(t, tc.scheme); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
