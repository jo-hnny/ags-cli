package cli

import (
	"reflect"
	"strings"
	"testing"
)

func TestExampleBlocks(t *testing.T) {
	tests := []struct {
		name     string
		examples []string
		want     string
	}{
		{
			name: "explicit blocks are preserved and separated",
			examples: []string{
				" \nExample - Custom create:\n  ags sandbox create --name demo\n\n  ags sandbox list\n ",
				" \n\t \n",
				"Example - Custom delete:\n  ags sandbox delete demo",
			},
			want: strings.Join([]string{
				"Example - Custom create:",
				"  ags sandbox create --name demo",
				"",
				"  ags sandbox list",
				"",
				"Example - Custom delete:",
				"  ags sandbox delete demo",
			}, "\n"),
		},
		{
			name: "plain commands get indexed auto titles",
			examples: []string{
				"  ags sandbox create --name demo  ",
				"ags sandbox list --output json",
				"ags sandbox get --name demo\n\n  ags sandbox list",
				"ags sandbox delete --name demo",
			},
			want: strings.Join([]string{
				"Example - Basic usage:",
				"  ags sandbox create --name demo",
				"",
				"Example - Common option:",
				"  ags sandbox list --output json",
				"",
				"Example - JSON output:",
				"  ags sandbox get --name demo",
				"",
				"    ags sandbox list",
				"",
				"Example - Advanced usage:",
				"  ags sandbox delete --name demo",
			}, "\n"),
		},
		{
			name: "blank examples are skipped without renumbering titles",
			examples: []string{
				"\n \t",
				"ags sandbox list --output json",
				"  ",
				"ags sandbox delete demo",
			},
			want: strings.Join([]string{
				"Example - Common option:",
				"  ags sandbox list --output json",
				"",
				"Example - Advanced usage:",
				"  ags sandbox delete demo",
			}, "\n"),
		},
		{
			name: "only blank examples produce no blocks",
			examples: []string{
				"",
				" \n\t\n ",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := exampleBlocks(tt.examples...)
			if got != tt.want {
				t.Fatalf("exampleBlocks() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExampleCommands(t *testing.T) {
	tests := []struct {
		name   string
		blocks string
		want   []string
	}{
		{
			name: "extracts explicit blocks and preserves internal blank lines",
			blocks: strings.Join([]string{
				"ignored preamble",
				"Example - Custom create:",
				"  ags sandbox create --name demo",
				"    --timeout 30s",
				"",
				"Example - Basic usage:",
				"  ags sandbox list --output json",
				"",
				"  ags sandbox list --output yaml",
				"",
				"  Example - Empty:",
				"",
				"   ",
				"Example - Advanced usage:",
				"  ags sandbox delete --name demo  ",
				"",
			}, "\n"),
			want: []string{
				"ags sandbox create --name demo\n  --timeout 30s",
				"ags sandbox list --output json\n\nags sandbox list --output yaml",
				"ags sandbox delete --name demo",
			},
		},
		{
			name: "ignores pre-header content and empty blocks",
			blocks: strings.Join([]string{
				"ags sandbox create --name demo",
				"",
				"Example - Empty:",
				"",
				"  ",
				"Example - Also empty:",
				" \t ",
			}, "\n"),
			want: nil,
		},
		{
			name: "returns no commands when there are no headers",
			blocks: strings.Join([]string{
				"ags sandbox create --name demo",
				"",
				"ags sandbox list",
			}, "\n"),
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := exampleCommands(tt.blocks)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("exampleCommands() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestExampleBlocksCommandsRoundTrip(t *testing.T) {
	examples := []string{
		"ags sandbox create --name demo\n\nags sandbox list",
		"Example - Custom delete:\n  ags sandbox delete --name demo",
		" \n\t ",
	}
	blocks := exampleBlocks(examples...)

	for _, want := range []string{
		"Example - Basic usage:\n",
		"Example - Custom delete:\n",
	} {
		if !strings.Contains(blocks, want) {
			t.Fatalf("exampleBlocks() = %q, want to contain %q", blocks, want)
		}
	}
	if strings.Contains(blocks, "Example - Advanced usage:") {
		t.Fatalf("exampleBlocks() = %q, want whitespace-only example to be skipped", blocks)
	}

	got := exampleCommands(blocks)
	want := []string{
		"ags sandbox create --name demo\n\nags sandbox list",
		"ags sandbox delete --name demo",
	}
	assertExampleCommandSlices(t, got, want)
}

func assertExampleCommandSlices(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("example commands = %#v, want %#v", got, want)
	}
}
