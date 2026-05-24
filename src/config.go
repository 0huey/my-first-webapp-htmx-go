package main

import (
	"encoding/json"
	"log"
	"log/slog"
	"os"
	"slices"
	"slog"
)

type ParsedConfig struct {
	DbType       string
	DbPath       string
	DbUser       string
	DbPass       string
	LogFilePath  string
	LogErrorPath string
}

var config_files = []string{
	"/etc/mywebapp/config.json",
	"./config.json",
}

var db_type_options = []string{
	"sqlite",
	"postgres",
}

func ParseConfig() ParsedConfig {
	log.SetOutput(os.Stderr)

	var config ParsedConfig

	config_file_path, config_set := os.LookupEnv("CONFIG_FILE_PATH")

	if config_set {
		config_files = slices.Insert(config_files, 0, config_file_path)
	}

	config_set = false

	for _, path := range config_files {
		data, err := os.ReadFile(path)

		if err != nil {
			log.Printf("Trying to read config from %s. File not found\n", path)
			continue
		}

		err = json.Unmarshal(data, &config)

		if err != nil {
			log.Fatalf("Error reading config from %s:\n%v\n", path, err)
		} else {
			log.Println("Read config from:", path)
			config_set = true
			break
		}
	}

	if !config_set {
		log.Fatalln("Could not read config file")
	}

	var err_format = "Unknown config option in key %s: %s\nValid options:%v"

	if !slices.Contains(db_type_options, config.DbType) {
		log.Fatalf(err_format, "DbType", config.DbType, db_type_options)
	}

	return config
}

var outputfile os.File

func ConfigureLogging(config ParsedConfig) {
	var handle slog.Handler

	if len(config.LogFilePath) == 0 {
		handle = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		var err error
		outputfile, err = os.OpenFile(config.LogFilePath, os.O_APPEND)
	}
}
