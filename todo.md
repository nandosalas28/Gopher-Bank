# Backlog
Make non-technical diagram
Make technical diagrams (Authentication, Wire Transfers)
Think about Trazabilidad y Logging
Make the Postman test script

# Thinkg about how I would implement
Idempotency
A better Authentication Flow

# Implement Wire Transfer and AML Validations
Limite diario de transferencias de 2000 USD.

Cuentas bancarias - CRUD - Usuarios - Debito IN - Debito EX. 
Tranferencias - Web, Mobile, Suc.
Prestamos Personales - A clientes a 3 tazas de interes 3 meses 3%, 6 meses a 6%. 12 meses a 9%
Estado de cuenta por mes.
Bloqueo de cuentas - UIF/ recibir notificacion numero de cuenta bloquear justificacion,   si +80. 3 veces semana.

- Antifraude
- Score 40-99  si el riesgo +80, se bloquea la cuenta externa.
- depositos + 15,000, se bloquea
- Transferencias  Web +20000, Mobile +25000, Sucursal 100k Mas 3 movimientos con la misma cantidad por dia.
Mas de 2 abonos por dia a la misma cuenta.

# If possible
observabilidad, metricas,
Unit testing
Design and implement Loans

exec1@bank.local
client4@bank.local
client6@bank.local
client7@bank.local
