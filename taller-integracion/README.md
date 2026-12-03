Parte 1. Transferencia de archivos: ventas → contabilidad

(a) ¿Cuál es el total del día con el archivo original?

El total de ventas fue de 1095 dólares, sumando la laptop (850), el mouse (15) y el monitor (230).

(b) ¿Qué total dio con ventas-v2.csv y hubo algún error?

El resultado fue 0, con código de salida 0. No hubo un error del programa, sino un problema con el formato de los datos. La aplicación awk seguía sumando la tercera columna, pero ahora esa columna contenía los nombres de los productos.
Para evitarlo, ambas aplicaciones deben mantener un acuerdo sobre los nombres, el orden y los tipos de las columnas.
Parte 2. Base de datos compartida: dos aplicaciones, una tabla

(a) ¿Cuántas laptops ve inventario y cuánto tardó en verlo?

La aplicación inventario muestra 4 laptops después de registrar una venta. El cambio se refleja inmediatamente después de ejecutar commit().

(b) ¿Qué ganan y qué pierden las dos aplicaciones si ventas renombra la columna qty?

Las dos aplicaciones ganan porque comparten información actualizada en una misma base de datos.

Sin embargo, pierden independencia porque ambas dependen de la estructura de la base. Si ventas cambia el nombre de la columna qty, inventario podría dejar de funcionar porque utiliza ese nombre para consultar las cantidades.

Parte 3. Invocación remota: API

(a) ¿Qué devolvió cada llamada y qué significa cada resultado?

La consulta de laptop.json devolvió HTTP 200, lo que significa que el archivo fue encontrado.

La segunda consulta mostró el contenido JSON: {"prod":"laptop","precio":850}.

La consulta de mouse.json devolvió HTTP 404, porque el archivo no existe.

Al detener el servidor, el cliente ya no puede obtener el archivo porque no existe un servicio disponible para responder.

Las pruebas HTTP 200 y 404 se realizaron temporalmente en el puerto 8010, porque el puerto 8007 estaba ocupado por otro usuario del servidor compartido.

(b) ¿Qué le pasa al cliente cuando el servidor está caído y qué servicio de AWS usarías?

Cuando el servidor está apagado, el cliente no puede conectarse y recibe un error. Esto demuestra el acoplamiento síncrono, porque el cliente necesita que el servidor esté disponible para recibir una respuesta.

Utilizaría Amazon API Gateway, porque permite publicar y administrar APIs para que otras aplicaciones puedan consumir sus servicios.

Parte 4. Mensajería: el productor no espera al consumidor

(a) ¿Por qué el productor no tuvo que esperar al consumidor?

El productor no tuvo que esperar porque pudo dejar los tres pedidos en la carpeta cola/ aunque el consumidor estuviera apagado.

Después, el consumidor revisó la carpeta, procesó los mensajes y los trasladó a procesados/. Esto demuestra una integración asíncrona, porque las aplicaciones no necesitan trabajar al mismo tiempo.

(b) ¿Qué servicio de AWS cumple el papel de la carpeta cola/?

El servicio equivalente es Amazon SQS, porque permite almacenar mensajes temporalmente hasta que otra aplicación pueda recibirlos y procesarlos.
