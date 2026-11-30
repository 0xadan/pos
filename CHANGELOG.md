# Changelog

Cambios visibles para el Dueño, en orden cronológico inverso. Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [Sin publicar]
### Agregado
- T-PC1-03 (primera parte): el programa ya guarda los datos en una base propia (`pos.db`) dentro de la carpeta de datos. La crea sola al arrancar, con permisos solo para tu usuario, y registra esta PC como «Caja PC». Si la base o sus archivos tienen permisos abiertos, el programa no arranca. Todavía no hay pantallas ni ventas que la usen: la cola de tareas pendientes y el registro de auditoría llegan en la segunda parte de esta tarea.
- T-PC1-02: el sistema ya calcula los importes con centavos exactos, sin errores de redondeo. Quedan listas las reglas de cálculo que después vas a ver en pantalla: pesables por kilo o por importe (si pedís $1.000 de jamón a $12.000 el kilo, son 83 g) y reparto de un recargo o descuento total entre los productos para los informes (el sobrante de centavos va al producto más caro). Cuando el sistema calcula el precio de un producto (costo más margen, o un aumento masivo por porcentaje), lo redondea hacia arriba al múltiplo que configures: un cálculo de $1.130 queda en $1.150 y uno de $1.180 queda en $1.200. Un precio que escribas a mano no se toca, y un aumento en pesos tampoco se redondea. En la caja no se redondea ningún cobro: ni en efectivo ni con otros medios de pago. Los importes se muestran como $3.000 en pantalla y $3.000,00 en el ticket. Todavía no hay pantalla de venta: esto se verifica con las pruebas.
- T-PC1-01: el programa del POS ya arranca en la PC y responde en `http://127.0.0.1:7070/salud`, solo desde la misma máquina. Todavía no hay pantallas ni ventas: es la base sobre la que se construye el resto. Si la carpeta de datos `/var/lib/pos` no existe, el programa no arranca y avisa.
### Cambiado
### Corregido
