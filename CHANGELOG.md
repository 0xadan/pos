# Changelog

Cambios visibles para el Dueño, en orden cronológico inverso. Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [Sin publicar]
### Agregado
- T-PC1-02: el sistema ya calcula los importes con centavos exactos, sin errores de redondeo. Quedan listas las reglas de cálculo que después vas a ver en pantalla: pesables por kilo o por importe (si pedís $1.000 de jamón a $12.000 el kilo, son 83 g), reparto de un recargo o descuento total entre los productos para los informes (el sobrante de centavos va al producto más caro) y redondeo del efectivo hacia abajo: con múltiplo de $50, una venta de $4.980 pasa a $4.950. Si la venta en efectivo es menor que el múltiplo (por ejemplo $30), no se redondea. Los importes se muestran como $3.000 en pantalla y $3.000,00 en el ticket. Todavía no hay pantalla de venta: esto se verifica con las pruebas.
- T-PC1-01: el programa del POS ya arranca en la PC y responde en `http://127.0.0.1:7070/salud`, solo desde la misma máquina. Todavía no hay pantallas ni ventas: es la base sobre la que se construye el resto. Si la carpeta de datos `/var/lib/pos` no existe, el programa no arranca y avisa.
### Cambiado
### Corregido
