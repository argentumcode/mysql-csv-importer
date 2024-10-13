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
mysql-csv-importer --table <TABLE_NAME> --csv <PATH TO CSV FILE> (--delete) (--dry-run)
```

If the `--delete` option is set, all data in the table will be deleted before inserting the new data.  
If the `--dry-run` option is set, the transaction will not be committed.

## Transacation

Data insertion (including deletion) to MySQL is executed within a transaction. If the data insertion fails, there will be no changes to the table.
