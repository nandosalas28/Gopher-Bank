/*
Calificar :
Arquitectura de App
Diseño de dominio -
Seguridad
Concurrencia
Manejan los errores
Observabilidad
Metricas - Trazabilidad
Persistencia Seria - GORM
Performance - Que y porque X
Integracion otras APIs
Unit Test


Angel's Bank USD
-Core Banking - Minimo
Usuarios - CRUD - Clientes
Cuentas bancarias - CRUD - Usuarios - Debito IN - Debito EX. Score 40-99  si el riesgo +80. Ahorro, debito, cheques y empresarial
Tranferencias - Web, Mobile, Suc.
Prestamos Personales - A clientes a 3 tazas de interes 3 meses 3%, 6 meses a 6%. 12 meses a 9%
Estado de cuenta por mes.
Bloqueo de cuentas - UIF/ recibir notificacion numero de cuenta bloquear justificacion,   si +80. 3 veces semana.
Limite diario de transferencias de 2000 USD.
Auditoria -
Roles administrativos - Bloquear/Desbloquear cuentas, Revisiones, dia ayer, por usuario, cuenta. Crear ejecutivos
Area Contable - Bank cuento dinero tiene?, Cuanto dinero le deben?, Cuantos clientes tiene? Saldo al corte.
Metricas, de usuarios que consulten nuestros servicios,
Auth Sesiones, seguridad, DDoS, SQL injection,

- Antifraude
- depositos + 15000
-Transferencias  Web +20000, Mobile +25000, Sucursal 100k Mas 3 movimientos con la misma cantidad por dia.
Mas de 2 abonos por dia a la misma cuenta.

-Extra
Core

Robin - Tarjetas de credito.
Fer - Hipotecario, Automotriz, Prestamos sobre nomina, Simulador para los prestamos.

Go, GORM, Postgres, cache, XML/JSON, files, JWT, Resfresh token, bcrypt, ratelimit, cookie
//minimo
Recievers, functions calls, structs anidadas, go routines, clara implementacion de currencia vs structural
//M-A
Worker pools
asyncs jobs
retries
transactions ORM
lock
idempotencia
audit logs
soft delete
pagination
filters

// Tome el curso de Go Begineer - Middle

Fecha el 17 de junio en ODC varias personas invitadas, ejemplo los students CIC y CIO.
Individual o por equipos?  Equipos - 3 - 4
Frontend o sin? Sin Frontend.
Como sera la presentación en TL
*/