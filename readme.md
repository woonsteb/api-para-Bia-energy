README

API de consumo de energia para prueba tecnica Bia energy
backend hecho en Go usando el framework Gin Gonic y MySQL para consultar y agrupar el consumo de energia electrica. permite filtrar por medidores, rango de fechas y agrupacion por dia, semana o mes, devolviendo todo en formato json.

Archivos del proyecto:
main.go: codigo principal con la conexion a MySQL, las estructuras, la logica de agrupacion y las rutas.

- go.mod: archivo para manejar las dependencias de Go.

- go.sum: archivo con los hashes de seguridad de las librerias.

- .gitignore: lista de archivos que no se suben al repositorio (ejecutables y temporales).

- README.md: documentacion del proyecto.

Requisitos:
- tener go instalado (version 1.18 o superior).

- tener mysql activo (por ejemplo con XAMPP o phpmyadmin).

- tener la base de datos bia_energy cargada con su respectiva tabla consumptions.

Pasos para instalación y ejecución:
- clonar el repo e ingresar a la carpeta:

git clone https://github.com/woonsteb/api-para-Bia-energy.git
cd api-para-Bia-energy

- Preparar la base de datos en mysql:

- Prender el modulo de mysql en xampp.

- Entrar a phpmyadmin (http://localhost/phpmyadmin).

- Crear la base de datos llamada bia_energy y asegurarse de que la tabla consumptions tenga la data cargada.

- descargar las librerias de go:

go mod tidy

- poner a correr el servidor:

go run main.go

el servidor va a quedar escuchando en http://localhost:8080.

Como funciona el endpoint
ruta principal:

GET /consumption

Parametros que recibe por la url:

meters_ids: los ids de los medidores separados por comas (ejemplo: 1 o 1,2).

start_date: fecha de inicio en formato YYYY-MM-DD (ejemplo: 2023-01-01).

end_date: fecha final en formato YYYY-MM-DD (ejemplo: 2023-01-05).

kind_period: la agrupacion que quieres ver (daily, weekly o monthly).

Ejemplos de prueba
consulta diaria (daily):

solicitud:
GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-01-01&end_date=2023-01-05&kind_period=daily

respuesta:
{
"period": [
"2023-01-01",
"2023-01-02",
"2023-01-03",
"2023-01-04"
],
"data_graph": [
{
"meter_id": 1,
"address": "Calle 123 # 45-67",
"active": [
70275.25,
70627.68,
70976.08,
71325.19
],
"reactive_inductive": [0, 0, 0, 0],
"reactive_capacitive": [0, 0, 0, 0],
"exported": [0, 0, 0, 0]
}
]
}

Consulta semanal (weekly):

solicitud:
GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-01-01&end_date=2023-02-01&kind_period=weekly

respuesta:
{
"period": [
"01-2023",
"02-2023",
"03-2023",
"04-2023",
"05-2023"
],
"data_graph": [
{
"meter_id": 1,
"address": "Calle 123 # 45-67",
"active": [
501733.39,
470545.92,
543462.1,
566075.19,
166792.82
],
"reactive_inductive": [0, 0, 0, 0, 0],
"reactive_capacitive": [0, 0, 0, 0, 0],
"exported": [0, 0, 0, 0, 0]
}
]
}

Detalles de la solucion
redondeo de decimales: los valores del consumo acumulado en active estan redondeados a 2 decimales.

Agrupacion en mysql: las consultas usan la funcion DATE_FORMAT para agrupar segun el periodo solicitado (dia, semana o mes) directamente desde la base de datos.

Respuestas de error: si falta algun parametro o la conexion a la base de datos falla, la api devuelve una respuesta en json avisando que salio mal.

Ejecutar prueba unitaria: 
bash
go test -v