/*
 * O contrato só aceita texto, então a decodificação acontece aqui. O servidor
 * reconverte byte a byte quando o cabeçalho OFX declara Latin-1/1252; por isso
 * o cabeçalho passa a declarar UTF-8 (senão os acentos saem trocados).
 */
export function decodeStatement(bytes: ArrayBuffer): string {
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return new TextDecoder("windows-1252").decode(bytes);
  }
}

export function declareUtf8(ofx: string): string {
  const header = ofx
    .slice(0, 600)
    .replace(/CHARSET:\s*(1252|8859(-1)?)/i, "CHARSET:UTF-8")
    .replace(/ENCODING:\s*USASCII/i, "ENCODING:UTF-8")
    .replace(/(ISO-8859-1|WINDOWS-1252)/gi, "UTF-8");
  return header + ofx.slice(600);
}

export function readFile(file: File): Promise<ArrayBuffer> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as ArrayBuffer);
    reader.onerror = () => reject(new Error("leitura"));
    reader.readAsArrayBuffer(file);
  });
}
