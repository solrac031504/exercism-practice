package airportrobot

import "fmt"

// Greeter is an interface that defines the robot's language behavior.
type Greeter interface {
	LanguageName() string
	Greet(name string) string
}

// SayHello returns the language the robot speaks with the greeting of the name.
func SayHello(name string, greeter Greeter) string {
	return fmt.Sprintf("I can speak %s: %s!", greeter.LanguageName(), greeter.Greet(name))
}

type Italian struct { }

func (i Italian) LanguageName() string {
	return "Italian"
}

func (i Italian) Greet(name string) string {
	return fmt.Sprintf("Ciao %s", name)
}

type Portuguese struct { }

func (p Portuguese) LanguageName() string {
	return "Portuguese"
}

func (p Portuguese) Greet(name string) string {
	return fmt.Sprintf("Olá %s", name)
}