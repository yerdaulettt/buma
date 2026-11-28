psql -U $POSTGRES_USER -d $POSTGRES_DB -c "create role replica with replication login password '$POSTGRES_PASSWORD';"

echo "host replication replica 0.0.0.0/0 md5" >> /var/lib/postgresql/data/pg_hba.conf

psql -U $POSTGRES_USER -d $POSTGRES_DB "select pg_reload_conf();"