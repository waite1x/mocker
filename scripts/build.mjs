import { spawnSync } from "node:child_process";
import { cpSync, mkdirSync, readdirSync, rmSync } from "node:fs";
import { resolve } from "node:path";

const root = process.cwd();
const frontendDist = resolve(root, "frontend/dist");
const embeddedDist = resolve(root, "backend/web/dist");
const windowsGuiFlags = process.platform === "win32" ? ["-ldflags", "-H=windowsgui"] : [];

function run(command, args, cwd = root) {
  const result = spawnSync(command, args, {
    cwd,
    stdio: "inherit",
    shell: process.platform === "win32",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

const tray = process.argv.includes("--tray");
run("pnpm", ["--dir", "frontend", "build"]);

mkdirSync(embeddedDist, { recursive: true });
for (const name of readdirSync(embeddedDist)) {
  if (name !== "placeholder.txt") {
    rmSync(resolve(embeddedDist, name), { recursive: true, force: true });
  }
}
cpSync(frontendDist, embeddedDist, { recursive: true });
const output = tray ? "ReqMocker" : "mock-api";
const buildTags = tray ? ["-tags", "tray"] : [];

run(
  "go",
  [
    "build",
    "-trimpath",
    ...buildTags,
    ...windowsGuiFlags,
    "-o",
    resolve(root, process.platform === "win32" ? output + ".exe" : output),
    "./cmd/server",
  ],
  resolve(root, "backend"),
);
