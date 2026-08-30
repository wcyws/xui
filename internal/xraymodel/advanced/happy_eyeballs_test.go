package advanced

import "testing"

func TestNormalizeHappyEyeballsDefaultsAndExplicitFields(t *testing.T) {
	tests := []struct {
		name   string
		config HappyEyeballsConfig
		want   HappyEyeballsConfig
	}{
		{
			name: "empty config",
			want: HappyEyeballsConfig{
				Interleave:       1,
				MaxConcurrentTry: 4,
			},
		},
		{
			name: "explicit fields",
			config: HappyEyeballsConfig{
				PrioritizeIPv6:   true,
				TryDelayMs:       250,
				Interleave:       3,
				MaxConcurrentTry: 8,
			},
			want: HappyEyeballsConfig{
				PrioritizeIPv6:   true,
				TryDelayMs:       250,
				Interleave:       3,
				MaxConcurrentTry: 8,
			},
		},
		{
			name: "explicit ipv6 false",
			config: HappyEyeballsConfig{
				PrioritizeIPv6:   false,
				TryDelayMs:       125,
				Interleave:       2,
				MaxConcurrentTry: 5,
			},
			want: HappyEyeballsConfig{
				PrioritizeIPv6:   false,
				TryDelayMs:       125,
				Interleave:       2,
				MaxConcurrentTry: 5,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeHappyEyeballs(tc.config)
			if got != tc.want {
				t.Fatalf("NormalizeHappyEyeballs() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestNormalizeHappyEyeballsIsDeterministicAndInputPreserving(t *testing.T) {
	config := HappyEyeballsConfig{
		PrioritizeIPv6:   true,
		TryDelayMs:       500,
		Interleave:       0,
		MaxConcurrentTry: 0,
	}
	wantInput := config

	first := NormalizeHappyEyeballs(config)
	second := NormalizeHappyEyeballs(config)

	if first != second {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if config != wantInput {
		t.Fatalf("NormalizeHappyEyeballs() mutated input: got=%#v want=%#v", config, wantInput)
	}
}
