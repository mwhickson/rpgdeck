package cartridge

import (
	"math/rand"
	"testing"
)

func FuzzParseBytes(f *testing.F) {
	f.Add([]byte(""))
	f.Add(starterTOML)
	f.Add([]byte(`
[meta]
id = "fuzz"
name = "Fuzz"

[tables.a]
[[tables.a.entries]]
weight = 1
value = "plain"
`))
	f.Add([]byte(`
[tables.a]
[[tables.a.entries]]
weight = 1
value = "{table:a}"
`))

	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := ParseBytes(data)
		if err != nil {
			return
		}

		rng := rand.New(rand.NewSource(1))
		for name := range c.Tables {
			for i := 0; i < 5; i++ {
				_, _ = c.RollTable(rng, name)
			}
		}
	})
}

func FuzzInterpolate(f *testing.F) {
	for _, template := range []string{
		"plain text",
		"{table:a}",
		"{table:missing}",
		"{roll:1d6+1}",
		"{oracle:action}",
		"{oracle:missing}",
		"nested {table:a} and {roll:2d6}",
	} {
		f.Add(template)
	}

	c := Cartridge{
		Oracle: OracleConfig{
			Sparks: Sparks{
				Actions: []string{"Examine"},
			},
		},
		Tables: map[string]Table{
			"a": {Entries: []Entry{{Weight: 1, Value: "{table:a}"}}},
		},
	}

	f.Fuzz(func(t *testing.T, template string) {
		rng := rand.New(rand.NewSource(1))
		_, _ = c.interpolate(rng, template, 0)
	})
}
