# 0148 — Copia de datos del celular: por diferencias, con control y con los costos solo del Dueño

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND2-01
- Requisitos: RF-24, RF-95, RN-28, CP-105

## Contexto

El celular tiene que consultar precios con la PC apagada o sin internet. Para eso guarda productos, ofertas vigentes,
cuentas de cobro y clientes. Un celular se pierde y lo usan varias personas: lo guardado no puede mostrarle a una lo que
solo puede ver otra.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Bajar todo siempre | Simple, nunca queda algo viejo | Miles de productos cada 5 minutos |
| B. Diferencias con número de versión por fila | Exacto | Migración y un contador en cada escritura |
| C. Diferencias por `updated_at`, con control y copia entera diaria | Sin migración; usa lo que ya está | Con el reloj de la PC atrasado puede perder un cambio hasta un día |

## Decisión

Opción C.

1. **Una ruta por módulo**, de solo lectura: `GET /api/celular/copia/{catalogo?desde=,ofertas,cuentas,clientes}`. Solo el
   catálogo va por diferencias; el resto es chico y viaja entero.
2. **Cursor:** la hora de la PC menos 5 minutos. Vacío, ilegible o futuro trae todo.
3. **Control:** cantidad de productos, de códigos y suma de precios. Si no coincide, el celular baja todo. No ve un nombre
   ni un costo viejo; por eso una vez por día se baja todo.
4. **Costos solo del Dueño.** RF-95 nombra solo al Dueño, así que el Encargado los ve con conexión y no sin ella. Se borran
   del celular al salir el Dueño o entrar otra persona, haya o no conexión.
5. **Bloqueado no es salir.** A los 15 minutos la app se bloquea, pero sin conexión los costos se siguen viendo mientras
   nadie elija otro nombre: es lo que pide RF-95.
6. **La copia no es uso:** no reinicia los 15 minutos del Dueño (`OperadorCelularSinUso`) y va con `Cache-Control: no-store`.
7. **Entera o la anterior:** cada escritura en IndexedDB es una transacción, y lo que pidió una persona no se guarda si
   mientras tanto entró otra.

## Consecuencias

- Lo que cambie un producto o un código tiene que marcar `updated_at`. Quitar o mover un código marca al producto del que salió.
- Los datos quedan sin cifrar en el celular. La baja los borra la próxima vez que se conecta (RN-28).
- La app instalada y una pestaña abiertas a la vez comparten la copia sin coordinarse; se corrige con la entera del día.
