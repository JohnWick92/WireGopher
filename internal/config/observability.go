package config

type Observability struct {
	Alloy *Alloy `yaml:"alloy"`
}

type Alloy struct {
	Host *string `yaml:"host"`
	Port *string `yaml:"port"`
}
