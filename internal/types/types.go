package types

// Service defines the interface for the conversion service
type Service interface {
	Convert(input string) (string, error)
}
