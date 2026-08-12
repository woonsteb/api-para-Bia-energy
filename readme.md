README.md

consumo de energia API

backend desarrollado en Go utilizando Gin Gonic y MySQL para la consulta de datos acumulados de consumo de energía eléctrica filtrados por medidor, rango de fechas y tipo de periodo.

programas usados: Go, Gin Gonic, MySQL, Postman.

requisitos:

tener Go 1.18 o superior

tener el ervidor MySQL activo

cargar la base de datos bia_energy 

instalación y ejecución:

git clone URL_DE_SU_REPOSITORIO
cd NOMBRE_DE_SU_CARPETA
go mod tidy
go run main.go

el servidor responderá en http://localhost:8080.

endpoint: GET /consumption

parametros de consulta:

meters_ids: IDs de medidores separados por comas (Ejemplo: 1,2)

start_date: Fecha de inicio en formato YYYY-MM-DD (Ejemplo: 2023-01-01)

end_date: Fecha de fin en formato YYYY-MM-DD (Ejemplo: 2023-01-05)

kind_period: Tipo de agrupación (daily, weekly, monthly)

Ejemplo de petición:
GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-01-01&end_date=2023-01-05&kind_period=daily

Ejemplo de respuesta:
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