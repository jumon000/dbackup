package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "dbackup",
	Short: "A simple backup tool written in Go",
	Long: `dbackup is a command-line utility for backing up and restoring
multiple types of databases (MySQL, PostgreSQL, MongoDB, and SQLite).

It supports compression, local (and, in the future, cloud) storage,
scheduled backups, and Slack notifications.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to dbackup! Use 'dbackup --help' to see available commands.")
	},
	SilenceUsage: true,
}

func initConfig() {

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("$HOME/.dbackup")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {

		if verbose {
			fmt.Printf("Using config file: %s\n", viper.ConfigFileUsed())
		}
	}
}

func Execute() error {

	return rootCmd.Execute()
}

func init() {

	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is config.yaml in current directory or $HOME/.dbackup)")

	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
}
