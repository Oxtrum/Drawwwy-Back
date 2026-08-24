# Despliegue de IDs publicos

Este procedimiento despliega referencias publicas para los proyectos sin
invalidar los enlaces numericos existentes ni los documentos de tableros locales.

## Requisitos previos

1. La version del backend incluye la migracion `000005_projects_public_id` y el
   comando `backfill-project-public-ids`.
2. La version del frontend incluye `/editor/p/:publicID` y
   `/editor/local/:localRef`, manteniendo disponibles las rutas heredadas.
3. Usa un entorno que tenga configurados `DATABASE_URL` y `DIRECT_DATABASE_URL`
   de produccion. No ejecutes el backfill desde una estacion de trabajo que apunte
   a una base de datos desconocida.
4. Confirma que las compilaciones del backend y del frontend pasan antes de publicar.

## Orden de despliegue

1. Despliega la version del backend. Su migracion de inicio agrega un
   `projects.public_id` anulable, por lo que los clientes actuales siguen funcionando
   durante este paso.
2. Desde el entorno aprobado para operaciones de produccion, ejecuta el backfill
   idempotente:

   ```sh
   go run ./cmd/backfill-project-public-ids -batch-size 250
   ```

   Es seguro repetirlo. El comando solo actualiza filas donde `public_id IS
   NULL` y nunca cambia una referencia publica existente.
3. Verifica el backfill antes de desplegar el frontend:

   ```sql
   SELECT count(*) AS projects_without_public_id
   FROM projects
   WHERE public_id IS NULL;

   SELECT public_id, count(*)
   FROM projects
   WHERE public_id IS NOT NULL
   GROUP BY public_id
   HAVING count(*) > 1;
   ```

   Ambas consultas deben devolver cero filas pendientes.
4. Despliega la version del frontend. Las nuevas URL remotas usan
   `/editor/p/<public-id>`; las URL numericas antiguas redirigen en el navegador
   despues de abrirse correctamente.
5. Manten habilitados la ruta heredada `/editor/:id` y los endpoints numericos
   de la API. No agregues `NOT NULL` a `projects.public_id` ni elimines rutas
   heredadas durante este despliegue.

## Verificaciones basicas

Usa una cuenta propietaria, una cuenta editora y una cuenta lectora para verificar:

1. Crea un tablero remoto y confirma que la respuesta contiene un `public_id`
   de 16 caracteres.
2. Abre `/editor/p/<public-id>` directamente despues de recargar por completo.
3. Abre un enlace antiguo `/editor/<numeric-id>` y confirma que redirige a su
   URL publica canonica.
4. Renombra, guarda, duplica, comparte, cambia el rol de un miembro y elimina
   un tablero de prueba usando una URL publica.
5. Crea un tablero de invitado, vuelvelo a abrir mediante
   `/editor/local/<local-ref>`, duplicalo y confirma que ambas URL locales son distintas.
6. Abre un enlace de invitado heredado `/editor/<uuid>/local` y confirma que se
   normaliza a `/editor/local/<local-ref>` sin cambiar el documento.

## Monitoreo

Durante y despues del despliegue, monitorea los logs de Lambda y el seguimiento
de errores del frontend para estas senales:

- fallas de validacion por `referencia publica invalida`;
- respuestas `404` de `/api/v1/projects/ref/`;
- fallas de carga del proyecto inmediatamente despues de redirigir una URL heredada;
- errores del comando de backfill o un conteo de proyectos restantes distinto de cero.

## Reversion

Revertir el frontend es seguro porque los endpoints numericos de la API y las
rutas heredadas del editor siguen disponibles. Revertir el backend tambien es
compatible: el codigo anterior ignora la columna adicional anulable. No ejecutes
la migracion descendente en produccion despues de asignar IDs publicos; conserva
la columna y los datos hasta una version de deprecacion planificada por separado.
