// Funciones que el lienzo dibuja y el backend todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md). Cada control se dibuja
// solo si su bandera es true: al llegar el backend se pasa a true y se vuelve a ver. Los componentes y los stubs de lib
// siguen escritos; acá solo se decide si se muestran.
export const PENDIENTE = {
  /** Difundir › WhatsApp: «+ Otra foto del catálogo». */
  whatsappOtraFoto: false,
  /** Difundir › WhatsApp: «Proponer con IA». */
  whatsappProponerIA: false,
  /** Difundir › WhatsApp: «+ Guardar este» (diseño). */
  whatsappGuardarDiseno: false,
  /** Difundir › WhatsApp: una pieza con varias ofertas (multiselección). */
  whatsappVariasOfertas: false,
  /** Etiquetas: modelos de fábrica (elegir, «Probar» e imprimir). */
  etiquetasModelosFabrica: false,
  /** Cartel «Fiestas»: «Probar». */
  cartelFiestasProbar: false,
  /** Informes › Ventas: renglón «hora pico». */
  informeHoraPico: false,
  /** Asistente: «Armar oferta con estos». */
  asistenteArmarOferta: false,
  /** Configuración › Usuarios: «Permisos». */
  usuariosPermisos: false,
  /** Configuración › Usuarios: «Desbloquear». */
  usuariosDesbloquear: false,
  /** Configuración › Copias: «Hacer copia ahora». */
  copiaAhora: false,
  /** Configuración › Copias: «Recuperar una copia». */
  recuperarCopia: false,
  /** Configuración › Local y equipos: «Imprimir prueba», «Abrir cajón», «Probar balanza» y «Cambiar» tipo de balanza. */
  equiposPruebas: false,
  /** Configuración › Fiado: límite de deuda por cliente. */
  fiadoLimite: false,
  /** Primer uso: paso de la impresora. */
  primerUsoImpresora: false,
  /** Primer uso: «Subir lista». */
  primerUsoSubirLista: false,
  /** Primer uso: fila «Crear PIN». */
  primerUsoCrearPin: false,
  /** Primer uso: paso «Conectar cuenta». */
  primerUsoConectarCuenta: false,
} as const
