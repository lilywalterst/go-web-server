package main
import "os"
type Config struct {
    Port string
    Env  string
}
func loadConfig() Config {
    return Config{
        Port: getEnv("PORT", "8080"),
        Env:  getEnv("ENV", "dev"),
    }
}
func getEnv(k, def string) string {
    if v := os.Getenv(k); v != "" { return v }
    return def
}
