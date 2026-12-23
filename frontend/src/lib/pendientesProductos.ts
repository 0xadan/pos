// Funciones del lienzo de Productos que el backend todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md). Mientras la
// bandera sea false, el control no se dibuja: así nadie toca algo que responde «Todavía no está disponible.» o falla al
// final. Los componentes y los stubs de lib/gestionPanelesApi.ts quedan listos: al llegar el backend se pone en true.
export const PENDIENTE = {
  /** Panel «Para revisar» de Productos (ParaRevisar). */
  paraRevisar: false,
  /** Panel «Grupos sugeridos» de Grupos de precio (GruposSugeridos). */
  gruposSugeridos: false,
  /** Chip «Con costo nuevo» de la lista de grupos y aviso «El costo subió…» de la ficha del grupo. */
  costoNuevo: false,
  /** Campo «Stock inicial» del alta. */
  stockInicial: false,
  /** Campo «Avisar con» (stock mínimo) de la ficha. */
  avisarCon: false,
  /** «Borrar rubro» de Categorías y rubros. */
  borrarRubro: false,
  /** Elección de color y «Botón en la caja» del rubro. */
  colorRubro: false,
  /** «Elegir varios» y «Juntar en un grupo». */
  juntarGrupo: false,
} as const
