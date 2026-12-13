#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Gera docs/STATE.md a partir dos artefatos reais do repositório.

Uso:
    python scripts/atualizar-state.py --write   # grava docs/STATE.md
    python scripts/atualizar-state.py --check   # sai 1 se o arquivo está defasado

A saída é determinística: sem data, hora nem hash, para o `--check` continuar
verde depois de rebase ou merge. Só lê arquivos versionados; nunca abre .env,
cofre ou banco.
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

RAIZ = Path(__file__).resolve().parent.parent
SAIDA = Path("docs") / "STATE.md"

RE_OPERATION_ID = re.compile(r"operationId:\s*(\w+)")
RE_STUB = re.compile(r"func\s+\(s\s+\*Server\)\s+(\w+)")
RE_ROTA_WEB = re.compile(r'<Route\s+path="([^"]+)"')
RE_GO = re.compile(r"^go\s+(\S+)", re.MULTILINE)
RE_SECAO = re.compile(r"^##\s+(.+)$")
RE_FEITA = re.compile(r"^\s*-\s*\[x\]", re.IGNORECASE)
RE_ABERTA = re.compile(r"^\s*-\s*\[\s\]")


def _texto(p: Path) -> str:
    return p.read_text(encoding="utf-8", errors="replace")


def contar_operacoes(raiz: Path) -> int:
    return len(RE_OPERATION_ID.findall(_texto(raiz / "api" / "openapi.yaml")))


def listar_stubs(raiz: Path) -> list[str]:
    nomes = RE_STUB.findall(_texto(raiz / "internal" / "httpapi" / "unimplemented.go"))
    return sorted(set(nomes))


def listar_migrations(raiz: Path) -> list[str]:
    pasta = raiz / "internal" / "store" / "migrations"
    return sorted(p.stem for p in pasta.glob("*.sql"))


def listar_rotas_web(raiz: Path) -> list[str]:
    return RE_ROTA_WEB.findall(_texto(raiz / "web" / "src" / "App.tsx"))


def progresso_roadmap(raiz: Path) -> list[tuple[str, int, int]]:
    """Devolve (seção, feitas, abertas) na ordem do arquivo."""
    linhas = _texto(raiz / "openspec" / "changes" / "hub-roadmap-v2" / "tasks.md").splitlines()
    secoes: list[tuple[str, int, int]] = []
    atual = None
    for linha in linhas:
        m = RE_SECAO.match(linha)
        if m:
            if atual is not None:
                secoes.append(atual)
            atual = [m.group(1).strip(), 0, 0]
            continue
        if atual is None:
            continue
        if RE_FEITA.match(linha):
            atual[1] += 1
        elif RE_ABERTA.match(linha):
            atual[2] += 1
    if atual is not None:
        secoes.append(atual)
    return [(s, f, a) for s, f, a in secoes]


def versoes(raiz: Path) -> dict[str, str]:
    go = RE_GO.search(_texto(raiz / "go.mod"))
    pkg = json.loads(_texto(raiz / "web" / "package.json"))
    deps = {**pkg.get("dependencies", {}), **pkg.get("devDependencies", {})}

    def limpa(v: str) -> str:
        return v.lstrip("^~=v") if v else "?"

    return {
        "Go": go.group(1) if go else "?",
        "React": limpa(deps.get("react", "")),
        "Vite": limpa(deps.get("vite", "")),
        "TypeScript": limpa(deps.get("typescript", "")),
    }


def gerar(raiz: Path = RAIZ) -> str:
    operacoes = contar_operacoes(raiz)
    stubs = listar_stubs(raiz)
    migrations = listar_migrations(raiz)
    rotas_web = listar_rotas_web(raiz)
    progresso = progresso_roadmap(raiz)
    versao = versoes(raiz)
    prontas = operacoes - len(stubs)

    feitas = sum(f for _, f, _ in progresso)
    abertas = sum(a for _, _, a in progresso)
    total = feitas + abertas
    pct = (feitas * 100) // total if total else 0

    linhas: list[str] = [
        "# Estado do Hub_Invest",
        "",
        "Arquivo gerado por `python scripts/atualizar-state.py --write`. Não edite à mão.",
        "Para detectar defasagem: `task state-check`.",
        "",
        "## Resumo",
        "",
        f"- Operações no contrato OpenAPI: {operacoes}",
        f"- Rotas prontas: {prontas}",
        f"- Stubs respondendo 501: {len(stubs)}",
        f"- Migrations: {len(migrations)}"
        + (f" (última: `{migrations[-1]}`)" if migrations else ""),
        f"- Rotas do app web: {len(rotas_web)}",
        f"- Roadmap: {feitas} tarefas feitas de {total} ({pct}%)",
        "- Versões: "
        + ", ".join(f"{k} {v}" for k, v in versao.items()),
        "",
        "## Stubs 501",
        "",
    ]
    if stubs:
        linhas += [f"- `{nome}`" for nome in stubs]
    else:
        linhas.append("- nenhum")

    linhas += ["", "## Migrations", ""]
    if migrations:
        linhas.append("- " + ", ".join(f"`{m}`" for m in migrations))
    else:
        linhas.append("- nenhuma")

    linhas += ["", "## Rotas do app web", ""]
    if rotas_web:
        linhas += [f"- `{rota}`" for rota in rotas_web]
    else:
        linhas.append("- nenhuma")

    linhas += ["", "## Progresso por fase/épico", "", "| Seção | Feitas | Abertas |", "|---|---|---|"]
    for secao, f, a in progresso:
        if f or a:
            linhas.append(f"| {secao} | {f} | {a} |")

    linhas += [
        "",
        "## Como atualizar",
        "",
        "- `task state-update` regenera este arquivo depois de mudar contrato, stub, migration ou `tasks.md`.",
        "- `task state-check` falha quando o arquivo está defasado; rode antes do push.",
        "",
    ]
    return "\n".join(linhas)


def normalizar(texto: str) -> str:
    return texto.replace("\r\n", "\n")


def main(argv: list[str] | None = None, raiz: Path = RAIZ) -> int:
    parser = argparse.ArgumentParser(description="Gera e confere docs/STATE.md.")
    grupo = parser.add_mutually_exclusive_group(required=True)
    grupo.add_argument("--write", action="store_true", help="grava docs/STATE.md")
    grupo.add_argument("--check", action="store_true", help="sai 1 se estiver defasado")
    args = parser.parse_args(argv)

    novo = gerar(raiz)
    destino = Path(raiz) / SAIDA

    if args.write:
        destino.parent.mkdir(parents=True, exist_ok=True)
        destino.write_text(novo, encoding="utf-8", newline="\n")
        print(f"STATE.md gravado ({len(novo.splitlines())} linhas)")
        return 0

    atual = normalizar(destino.read_text(encoding="utf-8")) if destino.exists() else ""
    if atual == novo:
        print("STATE.md em dia")
        return 0
    antigas = atual.splitlines()
    novas = novo.splitlines()
    diferentes = sum(1 for a, b in zip(antigas, novas) if a != b) + abs(len(antigas) - len(novas))
    print(f"STATE.md defasado: {diferentes} linha(s) diferente(s). Rode task state-update.")
    for a, b in zip(antigas, novas):
        if a != b:
            print(f"  - {a!r}")
            print(f"  + {b!r}")
            break
    return 1


if __name__ == "__main__":
    sys.exit(main())
