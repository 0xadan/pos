// Íconos de las láminas del celular (docs/diseno/android/iconos.js): trazo de 2 px, caja de 24, puntas redondas.
export const ICONOS = {
  inicio: '<path d="M4 11 12 4l8 7v8a1 1 0 0 1-1 1h-4v-6h-6v6H5a1 1 0 0 1-1-1z"/>',
  caja: '<path d="M3 8 12 3l9 5v8l-9 5-9-5z"/><path d="m3 8 9 5 9-5M12 13v8"/>',
  carro: '<path d="M3 4h2l2.4 10.2a1 1 0 0 0 1 .8h8.9a1 1 0 0 0 1-.8L20 7H6.2"/><circle cx="9.5" cy="19" r="1.4"/><circle cx="17" cy="19" r="1.4"/>',
  imprimir: '<path d="M7 9V4h10v5M7 17H4v-7h16v7h-3M7 14h10v6H7z"/>',
  mas: '<path d="M4 7h16M4 12h16M4 17h16"/>',
  aldia: '<path d="M7 18a4 4 0 0 1-.6-7.96 6 6 0 0 1 11.5 1.5A3.5 3.5 0 0 1 17.5 18z"/><path d="m9.5 13 2 2 3.5-3.5"/>',
  sinred: '<path d="M7 18a4 4 0 0 1-.6-7.96A6 6 0 0 1 9 6.8M12.5 6.03a6 6 0 0 1 5.4 5.5A3.5 3.5 0 0 1 19 17.6M3 3l18 18"/>',
  subir: '<path d="M20 12a8 8 0 1 1-2.6-5.9M20 4v4h-4"/>',
  ir: '<path d="m9 6 6 6-6 6"/>',
  error: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5.5M12 16v.5"/>',
  apagado: '<circle cx="12" cy="12" r="8.5"/><path d="m6 6 12 12"/>',
  ok: '<circle cx="12" cy="12" r="8.5"/><path d="m8.5 12 2.5 2.5 4.5-5"/>',
  tilde: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
  persona: '<circle cx="12" cy="8.5" r="3.5"/><path d="M5 20a7 7 0 0 1 14 0"/>',
  celular: '<path d="M7 3h10v18H7z"/><path d="M11 18h2"/>',
  pc: '<path d="M3 5h18v11H3zM9 20h6M12 16v4"/>',
} as const

export type NombreIcono = keyof typeof ICONOS
