package config

import "time"

// ApplyEnvStrIfEmpty хелпер функция для Env конфига
func ApplyEnvStrIfEmpty(target *string, envValue string) {
	if envValue != "" {
		*target = envValue
	}
}

// ApplyEnvByteIfEmpty хелпер функция для Env конфига
func ApplyEnvByteIfEmpty(target *[]byte, envValue string) {
	if envValue != "" {
		*target = []byte(envValue)
	}
}

// ApplyEnvDurationIfEmpty хелпер функция для Env конфига
func ApplyEnvDurationIfEmpty(target *time.Duration, envValue int) {
	if envValue != 0 {
		*target = time.Duration(envValue) * time.Second
	}
}

// ApplyEnvBollIfEmpty хелпер функция для Env конфига
func ApplyEnvBollIfEmpty(target *bool, envValue bool) {
	if envValue {
		*target = true
	}
}
