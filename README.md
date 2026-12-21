# mysql-csv-importer

mysql-csv-importer is a tool to insert csv data into mysql database.

## Connection URL

The connection URL for the MySQL database can be specified in the following formats:

- Standard connection:

```
mysql://user:password@127.0.0.1:3306/database
```

- Connection with Unix socket:

```
mysql://user:password@127.0.0.1:3306/database?unix_socket=/sql/mysql.sock
```

- Connection with Cloud SQL instance:

```
mysql://user:password@localhost/database?cloudsql_instance=/cloudsql/sqldatabase
```

As an additional option for connecting to CloudSQL, you can set `cloudsql_connection_type` to either `private-ip`, `public-ip`, or `psc`. Additionally, by setting `cloudsql_use_iam` to `true`, IAM authentication can be enabled.

## CSV File format

The CSV file must have the table column names in the first row, and the data to be inserted from the second row onwards.
Lines can be commented out by placing a `#` at the beginning.

## Usage

Set the URL of the target database to the environment variable `DATABASE_URL`.

```
mysql-csv-importer --table <TABLE_NAME> --csv <PATH TO CSV FILE> [--null-value <VALUE>] [--delete] [--dry-run]
```

If the `--delete` option is set, all data in the table will be deleted before inserting the new data.  
If the `--dry-run` option is set, the transaction will not be committed.

### Empty strings and SQL NULL

By default, empty fields are passed to MySQL as empty strings. To store both empty strings and SQL NULL in the same column, choose a marker that does not occur in your data.

```sh
mysql-csv-importer --table users --csv users.csv --null-value '\N'
```

```csv
id,description
1,
2,\N
3,Hello
```

This inserts an empty string for row 1, SQL NULL for row 2, and `Hello` for row 3.
Matching is exact and applies to all data columns after CSV parsing, so `"\N"` also matches `\N`.

Use `--null-value ''` to convert all empty fields (including `""`) to SQL NULL.
You can also set a nonempty marker with the `NULL_VALUE` environment variable. The flag takes precedence.

## Transacation

Data insertion (including deletion) to MySQL is executed within a transaction. If the data insertion fails, there will be no changes to the table.
