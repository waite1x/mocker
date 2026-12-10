import { spawnSync } from "node:child_process";

function run(command, args) {
  const result = spawnSync(command, args, { stdio: "inherit", shell: process.platform === "win32" });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

run("pnpm", ["build:web"]);
run("go", ["build", "-trimpath", "-o", process.platform === "win32" ? "mock-api.exe" : "mock-api", "./cmd/server"]);
