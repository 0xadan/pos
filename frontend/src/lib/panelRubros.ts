// Las píldoras del panel son rubros (T-DIS-07 D1, D10): se agrupan las categorías por rubroId en
// orden de primera aparición (respeta la prioridad de Go). Sin rubro → solo en Más usados.
import type { CategoriaPanel, PanelLateral } from './panel'

export function agruparPorRubro(panel: PanelLateral): PanelLateral {
  const grupos = new Map<number, CategoriaPanel>()
  for (const c of panel.categorias) {
    if (c.rubroId <= 0 || c.rubroNombre.trim() === '') continue
    const g = grupos.get(c.rubroId)
    if (g === undefined) {
      grupos.set(c.rubroId, { categoriaId: c.rubroId, categoriaNombre: c.rubroNombre, rubroId: c.rubroId, rubroNombre: c.rubroNombre, atajo: c.atajo, productos: [...c.productos] })
    } else {
      g.productos.push(...c.productos)
    }
  }
  return { ...panel, categorias: [...grupos.values()] }
}
