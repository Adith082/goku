// internal/convert/converter_test.go
package convert_test  // Note: _test suffix = black-box testing (best practice)

import (
    "testing"
    "github.com/Adith082/goku/internal/config"
    "github.com/Adith082/goku/internal/convert"
)

func TestConvert_JSONtoYAML(t *testing.T) {
    input := config.Config{"name": "goku", "power": 9000}
    
    result, err := convert.Convert(input, "yaml")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if len(result) == 0 {
        t.Error("expected non-empty output")
    }
}