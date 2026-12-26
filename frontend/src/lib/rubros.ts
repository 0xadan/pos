// Nombre de rubro o de tecla sin acentos ni mayúsculas, para comparar.

export function normalizarNombre(texto: string): string {
  return texto
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .trim()
    .toLowerCase()
}
