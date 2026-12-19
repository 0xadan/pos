// Foto del alta de producto (RF-56, RF-12): la que elige el Dueño (archivo o webcam) o la que sugiere una fuente de códigos
// espera en memoria y se sube o se baja justo después de crear el producto. Estado de la ficha, sin DOM.
import type { FotoSugerida } from './ean'
import type { AvisoFoto } from './fotoProducto'
import { subirFotoDiferida, usarFotoSugeridaDiferida } from './fotoProducto'
import type { ClienteFotos } from './fotosApi'
import type { Producto } from './productosApi'

export class FotoAlta {
  /** Foto elegida, todavía sin subir. */
  pendiente = $state<Blob | null>(null)
  /** Vista previa de la foto elegida o de la sugerida que se eligió. */
  vista = $state<string | null>(null)
  /** Foto que sugiere una fuente para el código cargado. */
  sugerida = $state<FotoSugerida | null>(null)
  sugeridaElegida = $state(false)

  elegirDiferida(foto: Blob | null, vista: string | null): void {
    this.pendiente = foto
    this.vista = vista
    this.sugeridaElegida = false
  }

  /** «Usar esta foto» (RF-12): se baja al crear el producto. */
  usarSugerida(): void {
    if (this.sugerida === null) return
    this.pendiente = null
    this.vista = this.sugerida.url
    this.sugeridaElegida = true
  }

  /** La sugerencia es de otro código: se va (y su vista previa, si ya se había elegido). */
  nuevaSugerencia(s: FotoSugerida | null): void {
    if (this.sugeridaElegida) this.vista = null
    this.sugerida = s
    this.sugeridaElegida = false
  }

  /** Tras crear el producto: sube o baja la foto; si falla, el producto queda creado y se devuelve el aviso (RF-56). */
  async aplicar(fotos: ClienteFotos, p: Producto): Promise<{ producto: Producto; aviso: AvisoFoto | null }> {
    let producto = p
    let aviso: AvisoFoto | null = null
    if (this.pendiente !== null) {
      const r = await subirFotoDiferida(fotos, p.id, this.pendiente)
      if (r.aviso === null) producto = { ...p, fotoUrl: r.fotoUrl }
      else aviso = r.aviso
    } else if (this.sugeridaElegida && this.sugerida !== null) {
      const r = await usarFotoSugeridaDiferida(fotos, p.id, this.sugerida.codigo)
      if (r.aviso === null) producto = { ...p, fotoUrl: r.fotoUrl, fotoAtribucion: r.atribucion }
      else aviso = r.aviso
    }
    this.pendiente = null
    this.vista = null
    this.sugerida = null
    this.sugeridaElegida = false
    return { producto, aviso }
  }
}
