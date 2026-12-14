package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string
	DBDSN              string
	KeyDBAddr          string
	CustomerServiceURL string
	StateServiceURL    string
	PaymentServiceURL  string
	JWTSecret          string
	InternalAPIKey     string
	HTTPTimeout        time.Duration
	FabricEnabled      bool
	FabricMSPID        string
	FabricEndpoint     string
	FabricHostAlias    string
	FabricTLSCert      string
	FabricCertPath     string
	FabricKeyDir       string
	FabricChannel      string
	FabricChaincode    string
}

func Load() *Config {
	return &Config{
		Port:               getEnv("PORT", "8083"),
		DBDSN:              getEnv("DB_DSN", "operator_user:operator_pass@tcp(localhost:3309)/operator_db?parseTime=true"),
		KeyDBAddr:          getEnv("KEYDB_ADDR", "localhost:6379"),
		CustomerServiceURL: getEnv("CUSTOMER_SERVICE_URL", "http://localhost:8081"),
		StateServiceURL:    getEnv("STATE_SERVICE_URL", "http://localhost:8082"),
		PaymentServiceURL:  getEnv("PAYMENT_SERVICE_URL", "http://localhost:8084"),
		JWTSecret:          getEnv("JWT_SECRET", "super-secret-operator-jwt-key-change-in-prod"),
		InternalAPIKey:     getEnv("INTERNAL_API_KEY", "internal-service-mesh-key"),
		HTTPTimeout:        getDurationEnvSeconds("HTTP_TIMEOUT_SECONDS", 15*time.Second),
		FabricEnabled:      getEnv("FABRIC_ENABLED", "false") == "true",
		FabricMSPID:        getEnv("FABRIC_MSP_ID", "LandOperatorMSP"),
		FabricEndpoint:     getEnv("FABRIC_PEER_ENDPOINT", "localhost:9051"),
		FabricHostAlias:    getEnv("FABRIC_PEER_HOST_ALIAS", "peer0.operator.land.com"),
		FabricTLSCert:      getEnv("FABRIC_TLS_CERT", ""),
		FabricCertPath:     getEnv("FABRIC_CERT_PATH", ""),
		FabricKeyDir:       getEnv("FABRIC_KEY_DIR", ""),
		FabricChannel:      getEnv("FABRIC_CHANNEL", "landchannel"),
		FabricChaincode:    getEnv("FABRIC_CHAINCODE", "landregistry"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDurationEnvSeconds(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	return fallback
}
