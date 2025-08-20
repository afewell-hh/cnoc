package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hedgehog/hoss/cmd/hossfab/cmd/build"
	"github.com/hedgehog/hoss/cmd/hossfab/cmd/components"
	cmdconfig "github.com/hedgehog/hoss/cmd/hossfab/cmd/config"
	"github.com/hedgehog/hoss/cmd/hossfab/cmd/enterprise"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/engine"
	"github.com/hedgehog/hoss/cmd/hossfab/pkg/validation/rules"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var (
	cfgFile     string
	verbose     bool
	debug       bool
	quiet       bool
	dryRun      bool
	configDir   string
	workDir     string
	registry    string
	namespace   string
	kubeconfig  string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "hossfab",
	Short: "HOSS Fabric Configuration and ISO Generation Utility",
	Long: `hossfab is the primary interface for HOSS (Hedgehog Operational Support System) 
configuration management and ISO generation. It provides comprehensive tools for:

• Configuration management with multi-document YAML support
• HEMC component selection and dependency resolution  
• Progressive validation with enterprise compliance
• Bootable ISO generation with platform compatibility
• Enterprise integration with authentication and security
• Air-gapped deployment preparation and synchronization

Examples:
  hossfab init --template enterprise
  hossfab validate --strict --enterprise
  hossfab build --mode iso --air-gapped
  hossfab components list --available
  hossfab enterprise-config auth --provider ldap`,
	Version: "1.0.0",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func init() {
	// Set up logging
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.hoss/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "debug output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "quiet output")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "dry run mode")
	rootCmd.PersistentFlags().StringVar(&configDir, "config-dir", "", "configuration directory (default is $HOME/.hoss)")
	rootCmd.PersistentFlags().StringVar(&workDir, "work-dir", "", "working directory (default is .hoss/work)")
	rootCmd.PersistentFlags().StringVar(&registry, "registry", "", "component registry URL")
	rootCmd.PersistentFlags().StringVar(&namespace, "namespace", "hoss", "Kubernetes namespace")
	rootCmd.PersistentFlags().StringVar(&kubeconfig, "kubeconfig", "", "path to kubeconfig file")

	// Bind flags to viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	viper.BindPFlag("dry-run", rootCmd.PersistentFlags().Lookup("dry-run"))
	viper.BindPFlag("config-dir", rootCmd.PersistentFlags().Lookup("config-dir"))
	viper.BindPFlag("work-dir", rootCmd.PersistentFlags().Lookup("work-dir"))
	viper.BindPFlag("registry", rootCmd.PersistentFlags().Lookup("registry"))
	viper.BindPFlag("namespace", rootCmd.PersistentFlags().Lookup("namespace"))
	viper.BindPFlag("kubeconfig", rootCmd.PersistentFlags().Lookup("kubeconfig"))

	// Add subcommands
	rootCmd.AddCommand(cmdconfig.NewCommand())
	rootCmd.AddCommand(components.NewCommand())
	rootCmd.AddCommand(build.NewCommand())
	rootCmd.AddCommand(enterprise.NewCommand())
	rootCmd.AddCommand(newValidateCommand())
	rootCmd.AddCommand(newInitCommand())
	rootCmd.AddCommand(newVersionCommand())
	rootCmd.AddCommand(newCNOCCommand())
}

// initConfig reads in config file and ENV variables.
func initConfig() error {
	// Set up logging level
	switch {
	case debug:
		logrus.SetLevel(logrus.DebugLevel)
	case verbose:
		logrus.SetLevel(logrus.InfoLevel)
	case quiet:
		logrus.SetLevel(logrus.WarnLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}

	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}

		// Search config in home directory with name ".hoss" (without extension)
		viper.AddConfigPath(filepath.Join(home, ".hoss"))
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Environment variable prefix
	viper.SetEnvPrefix("HOSS")
	viper.AutomaticEnv()

	// If a config file is found, read it in
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found; ignore error
	}

	// Set up working directories
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".hoss")
	}
	if workDir == "" {
		workDir = filepath.Join(configDir, "work")
	}

	// Create directories if they don't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return fmt.Errorf("failed to create work directory: %w", err)
	}

	// Initialize global configuration
	globalConfig := &config.GlobalConfig{
		ConfigDir:  configDir,
		WorkDir:    workDir,
		Registry:   registry,
		Namespace:  namespace,
		Kubeconfig: kubeconfig,
		Verbose:    verbose,
		Debug:      debug,
		Quiet:      quiet,
		DryRun:     dryRun,
	}

	config.SetGlobalConfig(globalConfig)

	logrus.Debugf("Using config file: %s", viper.ConfigFileUsed())
	logrus.Debugf("Config directory: %s", configDir)
	logrus.Debugf("Work directory: %s", workDir)

	return nil
}

// newInitCommand creates the init command
func newInitCommand() *cobra.Command {
	var (
		template    string
		components  []string
		interactive bool
		dev         bool
		outputFile  string
	)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize new HOSS configuration",
		Long: `Initialize new HOSS configuration with template selection and component choice.

Templates:
  enterprise  - Production-ready enterprise configuration
  minimal     - Minimal configuration for testing and development  
  development - Development configuration with all components

Examples:
  hossfab init --template enterprise
  hossfab init --dev --interactive
  hossfab init --components argocd,prometheus,grafana
  hossfab init --config production.yaml --registry registry.company.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInit(cmd.Context(), template, components, interactive, dev, outputFile)
		},
	}

	cmd.Flags().StringVarP(&template, "template", "t", "enterprise", "configuration template (enterprise, minimal, development)")
	cmd.Flags().StringSliceVarP(&components, "components", "c", []string{}, "comma-separated list of components to enable")
	cmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "interactive configuration wizard")
	cmd.Flags().BoolVarP(&dev, "dev", "d", false, "development mode with all components enabled")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "hoss.yaml", "output configuration file")

	return cmd
}

// newValidateCommand creates the validate command
func newValidateCommand() *cobra.Command {
	var (
		strict     bool
		enterprise bool
		output     string
		platform   string
		schema     string
	)

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate HOSS configuration",
		Long: `Validate HOSS configuration with comprehensive error reporting.

Validation includes:
  - Schema validation (YAML syntax, structure, types)
  - Business rule validation (dependencies, compatibility)
  - Enterprise validation (security, compliance)
  - Deployment validation (platform compatibility)

Examples:
  hossfab validate
  hossfab validate --strict --enterprise
  hossfab validate --config production.yaml --output json
  hossfab validate --platform vmware --strict`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runValidate(cmd.Context(), strict, enterprise, output, platform, schema)
		},
	}

	cmd.Flags().BoolVar(&strict, "strict", false, "strict validation including deployment tests")
	cmd.Flags().BoolVar(&enterprise, "enterprise", false, "enterprise-specific validation rules")
	cmd.Flags().StringVarP(&output, "output", "o", "text", "output format (text, json, yaml)")
	cmd.Flags().StringVarP(&platform, "platform", "p", "", "platform-specific validation (qemu, vmware, aws, etc.)")
	cmd.Flags().StringVarP(&schema, "schema", "s", "", "custom schema file for validation")

	return cmd
}

// newVersionCommand creates the version command
func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("hossfab version %s\n", rootCmd.Version)
		},
	}
}

// newCNOCCommand creates the CNOC command wrapper
func newCNOCCommand() *cobra.Command {
	// Load the CNOC command from the separate file
	return cnocCmd
}

// runInit implements the init command logic
func runInit(ctx context.Context, template string, components []string, interactive bool, dev bool, outputFile string) error {
	logrus.Infof("Initializing HOSS configuration with template: %s", template)

	// TODO: Implement init logic
	// 1. Load template configuration
	// 2. Apply component selection
	// 3. Run interactive wizard if requested
	// 4. Generate configuration files

	return fmt.Errorf("init command not yet implemented")
}

// runValidate implements the validate command logic
func runValidate(ctx context.Context, strict bool, enterprise bool, output string, platform string, schema string) error {
	logrus.Infof("Validating HOSS configuration (strict: %v, enterprise: %v)", strict, enterprise)

	// Load configuration
	configFile := viper.GetString("config")
	if configFile == "" {
		configFile = "hoss.yaml"
	}

	config, err := loadConfiguration(configFile)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create validation engine
	validationEngine, err := createValidationEngine()
	if err != nil {
		return fmt.Errorf("failed to create validation engine: %w", err)
	}

	// Set up validation options
	opts := createValidationOptions(strict, enterprise, output, platform, schema)

	// Run validation
	result, err := validationEngine.ValidateConfiguration(ctx, config, opts)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Format and output results
	if err := outputValidationResult(result, output); err != nil {
		return fmt.Errorf("failed to output validation result: %w", err)
	}

	// Exit with error code if validation failed
	if !result.Valid {
		return fmt.Errorf("configuration validation failed")
	}

	return nil
}

// loadConfiguration loads a HOSS configuration from file
func loadConfiguration(filename string) (*config.HOSSConfiguration, error) {
	return config.LoadConfiguration(filename)
}

// createValidationEngine creates a validation engine
func createValidationEngine() (*engine.ValidationEngine, error) {
	return engine.NewValidationEngine()
}

// createValidationOptions creates validation options
func createValidationOptions(strict bool, enterprise bool, output string, platform string, schema string) *rules.ValidationOptions {
	opts := &rules.ValidationOptions{
		Strict:                   strict,
		Enterprise:               enterprise,
		Platform:                 platform,
		CustomSchemaPath:         schema,
		MaxConcurrentValidations: 10,
		Timeout:                  30 * time.Second,
	}

	// Set compliance frameworks based on enterprise mode
	if enterprise {
		opts.ComplianceFrameworks = []string{"soc2"}
	}

	return opts
}

// outputValidationResult outputs validation results
func outputValidationResult(result *rules.ValidationResult, format string) error {
	switch format {
	case "json":
		return outputValidationResultJSON(result)
	case "yaml":
		return outputValidationResultYAML(result)
	default:
		return outputValidationResultText(result)
	}
}

// outputValidationResultText outputs validation results as text
func outputValidationResultText(result *rules.ValidationResult) error {
	if result.Valid {
		fmt.Printf("✅ Configuration validation passed\n")
	} else {
		fmt.Printf("❌ Configuration validation failed\n")
	}

	fmt.Printf("\n📊 Validation Summary:\n")
	fmt.Printf("  Valid: %v\n", result.Valid)
	fmt.Printf("  Errors: %d\n", result.Metadata.ErrorCount)
	fmt.Printf("  Warnings: %d\n", result.Metadata.WarningCount)
	fmt.Printf("  Suggestions: %d\n", result.Metadata.SuggestionCount)
	fmt.Printf("  Duration: %v\n", result.Metadata.Duration)
	fmt.Printf("  Layers: %s\n", strings.Join(result.Metadata.ValidatedLayers, ", "))

	// Output errors
	if len(result.Errors) > 0 {
		fmt.Printf("\n❌ Errors:\n")
		for _, err := range result.Errors {
			fmt.Printf("  [%s] %s\n", err.Severity, err.Message)
			if err.Path != "" {
				fmt.Printf("    Path: %s\n", err.Path)
			}
			if err.Suggestion != "" {
				fmt.Printf("    Suggestion: %s\n", err.Suggestion)
			}
			fmt.Printf("\n")
		}
	}

	// Output warnings
	if len(result.Warnings) > 0 {
		fmt.Printf("\n⚠️  Warnings:\n")
		for _, warning := range result.Warnings {
			fmt.Printf("  %s\n", warning.Message)
			if warning.Path != "" {
				fmt.Printf("    Path: %s\n", warning.Path)
			}
			fmt.Printf("\n")
		}
	}

	// Output suggestions
	if len(result.Suggestions) > 0 {
		fmt.Printf("\n💡 Suggestions:\n")
		for _, suggestion := range result.Suggestions {
			fmt.Printf("  %s\n", suggestion.Message)
			if suggestion.Action != "" {
				fmt.Printf("    Action: %s\n", suggestion.Action)
			}
			if suggestion.Command != "" {
				fmt.Printf("    Command: %s\n", suggestion.Command)
			}
			fmt.Printf("\n")
		}
	}

	return nil
}

// outputValidationResultJSON outputs validation results as JSON
func outputValidationResultJSON(result *rules.ValidationResult) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

// outputValidationResultYAML outputs validation results as YAML
func outputValidationResultYAML(result *rules.ValidationResult) error {
	data, err := yaml.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal result as YAML: %w", err)
	}
	fmt.Print(string(data))
	return nil
}