import { ActionIcon, Button, Flexbox, Modal, Text } from "@lobehub/ui";
import { Download } from "lucide-react";
import { useState } from "react";
import { api } from "@/lib/client-api";
import { usePreferences } from "@/lib/preferences";
import { appUrl } from "@/lib/utils";
import { SingleSelect } from "./single-select";

const systems = { windows: "Windows", macos: "macOS", linux: "Linux" };
type Package = {
  filename: string;
  os: keyof typeof systems;
  arch: string;
  version: string;
  format: string;
};

export function LocalDownloads() {
  const { t } = usePreferences();
  const [open, setOpen] = useState(false);
  const [packages, setPackages] = useState<Package[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [system, setSystem] = useState("");
  const [arch, setArch] = useState("amd64");
  const title = t("downloads.title");

  async function load() {
    setOpen(true);
    setStatus("loading");
    try {
      const { data } = await api<{ data: Package[] }>("/api/downloads");
      const archives = data.filter((pkg) => {
        const format = pkg.os === "windows" ? "zip" : "tar.gz";
        return pkg.format === format && pkg.filename.endsWith("." + format);
      });
      const preferred = /Windows/i.test(navigator.userAgent)
        ? "windows"
        : /Mac/i.test(navigator.userAgent)
          ? "macos"
          : "linux";
      setSystem(archives.find((pkg) => pkg.os === preferred)?.os ?? archives[0]?.os ?? "");
      setPackages(archives);
      setStatus("ready");
    } catch {
      setStatus("error");
    }
  }

  const available = packages.filter((pkg) => pkg.os === system);
  const arches = [...new Set(available.map((pkg) => pkg.arch))];
  const selectedArch = arches.includes(arch) ? arch : arches[0];
  return (
    <>
      <Button className="hidden! md:inline-flex!" variant="ghost" icon={Download} onClick={load}>
        {title}
      </Button>
      <ActionIcon className="md:hidden!" icon={Download} title={title} aria-label={title} onClick={load} />
      <Modal open={open} title={title} centered footer={null} onCancel={() => setOpen(false)}>
        <Flexbox gap={12}>
          {status === "loading" ? (
            <Text>{t("common.loading")}</Text>
          ) : status === "error" ? (
            <>
              <Text>{t("downloads.error")}</Text>
              <Button onClick={load}>{t("downloads.retry")}</Button>
            </>
          ) : !packages.length ? (
            <Text>{t("downloads.empty")}</Text>
          ) : (
            <>
              <Text>{t("downloads.system")}</Text>
              <SingleSelect
                aria-label={t("downloads.system")}
                value={system}
                onChange={setSystem}
                options={[...new Set(packages.map((pkg) => pkg.os))].map((value) => ({
                  value,
                  label: systems[value],
                }))}
              />
              <Text>{t("downloads.architecture")}</Text>
              <SingleSelect
                aria-label={t("downloads.architecture")}
                value={selectedArch}
                onChange={setArch}
                options={arches.map((value) => ({
                  value,
                  label: value === "amd64" ? "x64 (AMD64)" : "ARM64",
                }))}
              />
              {available
                .filter((pkg) => pkg.arch === selectedArch)
                .map((pkg) => (
                  <Button
                    key={pkg.filename}
                    href={appUrl("/api/downloads/" + encodeURIComponent(pkg.filename))}
                    icon={Download}
                  >
                    {t("downloads.download")} v{pkg.version} · {pkg.format}
                  </Button>
                ))}
            </>
          )}
        </Flexbox>
      </Modal>
    </>
  );
}
