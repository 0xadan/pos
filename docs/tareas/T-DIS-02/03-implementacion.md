
## Tanda 0 — tokens y base (sin cambio visible)

- `frontend/src/app.css`: `@theme` con colores (18 del sistema + tintes de aviso por familia), radios (`tecla/boton/tarjeta/panel`), `--shadow-menu`, textos (`importe-xl`, `titulo`, `codigo`, `ticket`, `cuerpo`, `etiqueta`) y fuentes; `.caja` con `--caja-base` (16 px, 20 px desde 1600); `.sin-teclas/.con-teclas kbd`; `.aro-foco :focus-visible`. Ningún componente los usa.
- Desvíos para no cambiar nada visible:
  - Fuentes con nombre propio (`--font-caja`, `--font-caja-mono`), sin pisar `--font-sans`: el cambio de pila de toda la app queda para decidirlo con capturas en una tanda posterior (o se usa `font-caja` solo en la caja).
  - `:focus-visible` no es global: queda opt-in con la clase `.aro-foco` en la raíz de la caja (tanda 1 la activa).
- Verificación: vitest 3011/3011, eslint y svelte-check sin errores. Capturas (`antes-1`, `antes-2` en un worktree de HEAD, `despues-0` con los cambios): `make comparar-capturas` VERDE, 112 capturas, 0 errores.
- Peso gzip (`pnpm build`): JS 189206 B antes y después (sin cambio); CSS 6840 B -> 7011 B (+171 B, +2,5 %: solo las utilidades `.caja`, `.con-teclas`, etc., ya que Tailwind no emite los tokens sin usar).
- Pendiente de la línea base: latencia de escaneo no se midió en esta tanda (no se tocó JS).
