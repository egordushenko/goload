package scenario

type Scenario struct {
	Name      string            `yaml:"name"`
	Variables map[string]string `yaml:"variables"`
	Steps     []Step            `yaml:"steps"`
}

type Step struct {
	Name     string            `yaml:"name"`
	Request  *Request          `yaml:"request"`
	Extract  map[string]string `yaml:"extract"`
	Expect   Expect            `yaml:"expect"`
	Parallel []Step            `yaml:"parallel"`
}

type Request struct {
	Method  string            `yaml:"method"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
	Body    string            `yaml:"body"`
}

type Expect struct {
	Status int `yaml:"status"`
}
