# Observabilidad de consultas

## Objetivo

El backend registra una linea estructurada por request sin incluir SQL,
argumentos, IDs publicos ni contenido de usuario. Ejemplo:

```text
[HTTP] method=PUT route="/api/v1/projects/ref/{publicID}" status=200 duration_ms=42.10 db_queries=5 db_duration_ms=31.20 sync_source=legacy
```

`sync_source` acepta los valores `manual`, `idle` y `navigation` mediante el
header opcional `X-Sync-Source`. Un frontend anterior que no envia el header se
registra como `legacy`; cualquier otro valor se registra como `invalid`.

## Consulta de CloudWatch Logs Insights

```text
fields @timestamp, @message
| filter @message like /\[HTTP\]/
| parse @message /method=(?<method>\S+) route="(?<route>[^"]+)" status=(?<status>\d+) duration_ms=(?<duration_ms>[\d.]+) db_queries=(?<db_queries>\d+) db_duration_ms=(?<db_duration_ms>[\d.]+) sync_source=(?<sync_source>\S+)/
| stats count(*) as requests,
        sum(db_queries) as queries,
        avg(db_queries) as avg_queries,
        pct(db_queries, 95) as p95_queries,
        avg(duration_ms) as avg_duration_ms,
        pct(duration_ms, 95) as p95_duration_ms
  by method, route, sync_source
| sort queries desc
```

## Diagnostico SQL de solo lectura

Estas consultas no forman parte del deployment. Deben ejecutarse manualmente
contra el entorno que se quiera medir y nunca desde una estacion cuya conexion
no haya sido verificada.

```sql
SELECT
    count(*) AS stored_versions,
    count(DISTINCT project_id) AS projects_with_versions,
    pg_size_pretty(pg_total_relation_size('project_versions')) AS total_size
FROM project_versions;

SELECT
    project_id,
    count(*) AS stored_versions,
    min(created_at) AS first_version_at,
    max(created_at) AS last_version_at
FROM project_versions
GROUP BY project_id
ORDER BY stored_versions DESC
LIMIT 50;
```

Si `pg_stat_statements` esta habilitado:

```sql
SELECT
    calls,
    total_exec_time,
    mean_exec_time,
    rows,
    query
FROM pg_stat_statements
WHERE query ILIKE '%projects%'
   OR query ILIKE '%project_versions%'
ORDER BY calls DESC
LIMIT 50;
```

## Presupuestos objetivo

- dashboard: una query de proyectos;
- apertura: una query;
- sincronizacion exitosa: una o dos queries;
- nuevas filas de `project_versions`: cero.

Las optimizaciones N+1 y de resolucion duplicada fueron implementadas en la
fase 3. Las metricas incorporadas en la fase 1 permiten confirmar estos
presupuestos y compararlos contra la linea base del entorno desplegado.
