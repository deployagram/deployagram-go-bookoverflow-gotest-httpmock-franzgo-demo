package bookoverflow_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that TestMain starts for the package.
var (
	brokers     []string
	registryURL string
)

// TestMain starts one Kafka broker and Schema Registry for the package, and stops them after the tests.
func TestMain(m *testing.M) {
	stack, err := kafkastack.Start(context.Background())
	if err != nil {
		os.Stderr.WriteString("could not start Kafka: " + err.Error() + "\n")
		os.Exit(1)
	}
	brokers = []string{stack.Bootstrap}
	registryURL = stack.RegistryURL
	code := m.Run()
	stack.Stop()
	os.Exit(code)
}

func randomSuffix(t interface{ Fatal(...any) }) string {
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(raw)
}
