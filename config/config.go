package config

import (
	"gopkg.in/yaml.v3"
	"log"
	"os"
	"path"
	"path/filepath"
)

type DatabaseConfig struct {
	Type     string `yaml:"type"`
	Role     string `yaml:"role"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	SID      string `yaml:"sid,omitempty"`
}

type Config struct {
	Databases map[string]DatabaseConfig `yaml:"databases"`
}

func InitConfig() Config {
	var totalConfig Config
	executablePath, err := os.Executable()
	if err != nil {
		log.Fatalf("%s", err.Error())
	}
	curDir := filepath.Dir(executablePath)
	yamlFile, err := os.ReadFile(path.Join(curDir, "dbconf.yaml"))
	if err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}

	if err := yaml.Unmarshal(yamlFile, &totalConfig); err != nil {
		log.Fatalf("解析配置失败: %v", err)
	}

	// for name, db := range totalConfig.Databases {
	// 	fmt.Printf("数据库 %s 配置:\n", name)
	// 	fmt.Printf("  类型: %s\n", db.Type)
	// 	fmt.Printf("  主机: %s\n", db.Host)
	// 	fmt.Printf("  端口: %s\n", db.Port)
	// 	fmt.Printf("  用户名: %s\n", db.Username)

	// 	if db.SID != "" {
	// 		fmt.Printf("  SID: %s\n", db.SID)
	// 	}
	// 	fmt.Println()
	// }
	return totalConfig
}

func (config Config) FilterType(dbtype string) Config {
	for name, db := range config.Databases {
		if db.Type != dbtype {
			delete(config.Databases, name)
		}
	}
	return config
}

func (config Config) FilterRole(dbrole string) Config {
	for name, db := range config.Databases {
		if db.Role != dbrole {
			delete(config.Databases, name)
		}
	}
	return config
}
