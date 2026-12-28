// Con Alt las teclas del cobro se dibujan sobre el borde de abajo de su botón: no ensanchan ni mueven nada (0160 p.10).
export const TECLAS_SIN_MOVER =
  '[&.con-teclas_:has(>kbd.tecla-alt)]:relative [&.con-teclas_kbd.tecla-alt]:absolute [&.con-teclas_kbd.tecla-alt]:right-0.5 [&.con-teclas_kbd.tecla-alt]:-bottom-2 [&.con-teclas_kbd.tecla-alt]:z-2'
