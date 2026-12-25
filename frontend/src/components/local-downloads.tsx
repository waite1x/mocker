import { useState } from "react";
import { Download } from "lucide-react";
import { ActionIcon, Button, Modal, Select, Stack, Text } from "@mantine/core";
import { api } from "@/lib/client-api";
import { usePreferences } from "@/lib/preferences";
import { appUrl } from "@/lib/utils";

const systems = { windows: "Windows", macos: "macOS", linux: "Linux" } as const;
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
  const [system, setSystem] = useState<Package["os"] | "">("");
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
  const selectedArch = arches.includes(arch) ? arch : (arches[0] ?? "");
  return (
    <>
      <Button visibleFrom="md" variant="subtle" leftSection={<Download size={16} />} onClick={load}>
        {title}
      </Button>
      <ActionIcon
        hiddenFrom="md"
        variant="subtle"
        color="gray"
        size="lg"
        aria-label={title}
        onClick={load}
      >
        <Download size={18} />
      </ActionIcon>
      <Modal opened={open} title={title} centered onClose={() => setOpen(false)}>
        <Stack gap="sm">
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
              <Select
                withAlignedLabels
                checkIconPosition="right"
                label={t("downloads.system")}
                value={system || null}
                onChange={(value) => setSystem((value as Package["os"] | null) ?? "")}
                data={[...new Set(packages.map((pkg) => pkg.os))].map((value) => ({
                  value,
                  label: systems[value],
                }))}
                allowDeselect={false}
              />
              <Select
                withAlignedLabels
                checkIconPosition="right"
                label={t("downloads.architecture")}
                value={selectedArch || null}
                onChange={(value) => setArch(value ?? "")}
                data={arches.map((value) => ({
                  value,
                  label: value === "amd64" ? "x64 (AMD64)" : "ARM64",
                }))}
                allowDeselect={false}
              />
              {available
                .filter((pkg) => pkg.arch === selectedArch)
                .map((pkg) => (
                  <Button
                    key={pkg.filename}
                    component="a"
                    href={appUrl("/api/downloads/" + encodeURIComponent(pkg.filename))}
                    leftSection={<Download size={16} />}
                  >
                    {t("downloads.download")} v{pkg.version} · {pkg.format}
                  </Button>
                ))}
            </>
          )}
        </Stack>
      </Modal>
    </>
  );
}
