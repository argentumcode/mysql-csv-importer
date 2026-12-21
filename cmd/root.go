package cmd

import (
	"crypto/rand"
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/argentumcode/mysql-csv-importer/csvimport"
	"github.com/argentumcode/mysql-csv-importer/version"

	"cloud.google.com/go/cloudsqlconn"
	cloudsqlmysql "cloud.google.com/go/cloudsqlconn/mysql/mysql"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// CloudSQLDriverConfig is a configuration for CloudSQL driver
type CloudSQLDriverConfig struct {
	SchemeName string
	PSC        bool
	PrivateIP  bool
	PublicIP   bool
	IAMAuth    bool
}

func (c *CloudSQLDriverConfig) RegisterDriver() (func() error, error) {
	var opts []cloudsqlconn.Option
	if c.PrivateIP {
		opts = append(opts, cloudsqlconn.WithDefaultDialOptions(cloudsqlconn.WithPrivateIP()))
	}
	if c.PublicIP {
		opts = append(opts, cloudsqlconn.WithDefaultDialOptions(cloudsqlconn.WithPublicIP()))
	}
	if c.PSC {
		opts = append(opts, cloudsqlconn.WithDefaultDialOptions(cloudsqlconn.WithPSC()))
	}
	if c.IAMAuth {
		opts = append(opts, cloudsqlconn.WithIAMAuthN())
	}

	return cloudsqlmysql.RegisterDriver(c.SchemeName, opts...)
}

func parseDatabaseURL(u string) (string, string, *CloudSQLDriverConfig, error) {
	dbURL, err := url.Parse(u)
	if err != nil {
		return "", "", nil, fmt.Errorf("invalid database url: %w", err)
	}
	if dbURL.Scheme == "mysql" {
		config := mysql.NewConfig()
		config.User = dbURL.User.Username()
		config.Passwd, _ = dbURL.User.Password()
		config.DBName = dbURL.Path[1:]
		schemaName := "mysql"
		var cloudSQLConfig *CloudSQLDriverConfig
		if unixSocket := dbURL.Query().Get("unix_socket"); unixSocket != "" {
			config.Net = "unix"
			config.Addr = unixSocket
		} else if cloudSqlInstance := dbURL.Query().Get("cloudsql_instance"); cloudSqlInstance != "" {
			randBytes := make([]byte, 12)
			if _, err := rand.Read(randBytes); err != nil {
				return "", "", nil, fmt.Errorf("failed to generate random bytes: %w", err)
			}

			schemaName = fmt.Sprintf("cloudsql-mysql-%x", randBytes)
			config.Net = schemaName
			config.Addr = cloudSqlInstance

			cloudSQLConfig = &CloudSQLDriverConfig{
				SchemeName: schemaName,
			}
			if connectionType := dbURL.Query().Get("cloudsql_connection_type"); connectionType == "private-ip" {
				cloudSQLConfig.PrivateIP = true
			} else if connectionType == "public-ip" {
				cloudSQLConfig.PublicIP = true
			} else if connectionType == "psc" {
				cloudSQLConfig.PSC = true
			}
			if dbURL.Query().Get("cloudsql_use_iam") == "true" {
				cloudSQLConfig.IAMAuth = true
			}
		} else {
			port := dbURL.Port()
			if port == "" {
				port = "3306"
			}
			config.Net = "tcp"
			config.Addr = fmt.Sprintf("%s:%s", dbURL.Hostname(), port)
		}
		return schemaName, config.FormatDSN(), cloudSQLConfig, nil
	} else {
		return "", "", nil, fmt.Errorf("unsupported database scheme: %s", dbURL.Scheme)
	}
}

func readCSV(r io.Reader) ([][]string, error) {
	csvReader := csv.NewReader(r)
	csvReader.Comment = '#'
	data, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csv parse: %w", err)
	}
	return data, nil
}

func mustMarkFlagRequired(cmd *cobra.Command, name ...string) {
	for _, n := range name {
		if err := cmd.MarkFlagRequired(n); err != nil {
			panic(err)
		}
	}
}
func mustMarkFlagFilename(cmd *cobra.Command, name ...string) {
	for _, n := range name {
		if err := cmd.MarkFlagFilename(n); err != nil {
			panic(err)
		}
	}
}

func newImporter() *csvimport.CSVImporter {
	importer := csvimport.NewCSVImporter()
	importer.Delete = viper.GetBool("delete")
	importer.DryRun = viper.GetBool("dry-run")
	if viper.IsSet("null-value") {
		value := viper.GetString("null-value")
		importer.NullValue = &value
	}
	return importer
}

func NewRootCoomand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "mysql-csv-importer",
		Short:        "mysql-csv-importer is a tool to insert csv data into mysql database",
		SilenceUsage: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			// RequiredFlagが環境変数で設定された場合には、その値をcmd.Flags()に戻すことでエラーを回避する
			cmd.Flags().VisitAll(func(f *pflag.Flag) {
				if viper.IsSet(f.Name) && f.Value.Type() == "string" {
					if err := cmd.Flags().Set(f.Name, viper.GetString(f.Name)); err != nil {
						panic(err)
					}
				}
			})
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			driver, dsn, cloudSql, err := parseDatabaseURL(viper.GetString("database-url"))
			if err != nil {
				return fmt.Errorf("invalid database url: %w", err)
			}
			if cloudSql != nil {
				if _, err := cloudSql.RegisterDriver(); err != nil {
					return fmt.Errorf("failed to register cloudsql driver: %w", err)
				}
			}
			db, err := sqlx.Open(driver, dsn)
			if err != nil {
				return fmt.Errorf("open database: %w", err)
			}

			csvFile, err := os.Open(viper.GetString("csv"))
			if err != nil {
				return fmt.Errorf("open csv file: %w", err)
			}

			csvRecords, err := readCSV(csvFile)
			if err != nil {
				return fmt.Errorf("read csv file: %w", err)
			}

			importer := newImporter()
			if err := importer.Import(cmd.Context(), cmd.OutOrStdout(), db, viper.GetString("table"), csvRecords); err != nil {
				return fmt.Errorf("import csv: %w", err)
			}
			return nil
		},
		Version: version.Version,
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	cmd.Flags().String("database-url", "", "URL of the database to connect e.g. mysql://user:password@127.0.0.1:3306/dbname?unix_socket=/tmp/mysql.sock")
	_ = viper.BindPFlag("database-url", cmd.Flags().Lookup("database-url"))

	cmd.Flags().String("table", "", "Table name to insert csv data")
	_ = viper.BindPFlag("table", cmd.Flags().Lookup("table"))

	cmd.Flags().String("csv", "", "CSV file to insert")
	_ = viper.BindPFlag("csv", cmd.Flags().Lookup("csv"))

	cmd.Flags().String("null-value", "", "Insert SQL NULL for fields matching this value exactly (use '' for empty fields)")
	_ = viper.BindPFlag("null-value", cmd.Flags().Lookup("null-value"))

	cmd.Flags().Bool("delete", false, "Delete table data before import CSV file")
	_ = viper.BindPFlag("delete", cmd.Flags().Lookup("delete"))

	cmd.Flags().Bool("dry-run", false, "Do not commit transaction")
	_ = viper.BindPFlag("dry-run", cmd.Flags().Lookup("dry-run"))

	mustMarkFlagRequired(cmd, "database-url", "table", "csv")
	mustMarkFlagFilename(cmd, "csv")

	return cmd
}
