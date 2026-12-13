# Verificación — T-DIS-03 (sobre fc566e2)

| Chequeo | Resultado |
| :--- | :--- |
| `make test` | verde: Vitest 3133 pruebas en 92 archivos, más Go y scripts |
| `make lint` | verde |
| `make test-e2e` | verde: 130 + 133 + 116 = 379 |
| Capturas (`make capturas-diseno`, 112 PNG) | cambian las 12 del cobro (`06*`) y las 2 del cobro de cuenta (`10-*`). Fuera de eso, solo ruido: la hora «Abrió Dueño · hh:mm» y la fecha del cierre X (15:28 → 20:32), y bordes de 1–2 px que varían entre corridas. Carpetas: `../pos-rediseno/t-dis-03/antes-1`, `antes-2`, `final` |
| JS gzip | 201.460 B (+1,7 % sobre la base de la tarea, 198.042; tope del plan +5 %) |
| CSS gzip | 9.314 B |
| Latencia de escaneo | base 21,7 ms p95 (la caja no cambió; el cobro no está en el camino del escaneo) |
| Script de `ModalCobro.svelte` | 573 líneas (tope 574) |
| Maestro, backend, `config/atajos.json`, stores del cobro | sin tocar (`git diff 8cbe312..HEAD --stat`) |
| CHANGELOG | entrada «Cobro con el diseño nuevo («Mostrador»)» |
| Revisión | ronda 1: 4 IMPORTANTES corregidos; ronda 2 sin BLOQUEANTES ni IMPORTANTES |
