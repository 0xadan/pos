
# Revisión de la pantalla (2026-12-17, carril c3)
Revisores: alcance, dinero, pruebas (11 mutaciones, 2 vivas), disenador (13 estados contra los dibujos de Almacén). Sin BLOQUEANTE.
Corregidos: IMPORTANTE pruebas (`sinVentas` con solo la neta distinta de 0, ahora con prueba), IMPORTANTE alcance (condición 2: la e2e comprueba que con el GET de resultado en 500 «Guardar» queda apagado y sale la nota), diseño (título de la fila a dos renglones sin cortar y fila más alta, orden «Combos sugeridos | Lista de ofertas», caja suave de «Todavía no tuvo ventas»).
Aceptados y listados para el Dueño: «Cargando…» con ícono de rayas y no con el círculo de tres puntos; tilde pegada en «✓ Vigente» y «✓ Final»; ícono de calendario nativo en «Hasta»; formulario unos 5–9 px más abajo en las pestañas; con el GET de resultado en error la ficha vigente bloquea título y fecha (decisión de falla cerrada del plan, condición 2); frecuencia redondeada a la décima (coincide con el dibujo; la condición decía «truncada»); `404` con código distinto de `no_existe` sin prueba aparte.
Revisores: alcance, dinero, pruebas, disenador
