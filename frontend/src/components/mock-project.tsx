import { ActionIcon, Alert, Center, Group, Loader, Select, Stack } from "@mantine/core";
import { Pencil, Plus } from "lucide-react";
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { api } from "@/lib/client-api";
import { appBasePath, appUrl, mockPrefix } from "@/lib/utils";
import { usePreferences } from "@/lib/preferences";
import { PromptDialog } from "./managed-dialog";
import { ProjectId } from "./project-id";
import { toast } from "./toast";

type Project = { id: string; name: string };

function projectClient(id: string) {
  const base = "/api/projects/" + encodeURIComponent(id);
  return {
    endpoint: appUrl(mockPrefix() + "/" + id),
    exportUrl: appUrl(base + "/endpoints/export"),
    api: async <T,>(path: string, init?: RequestInit) => {
      const url = new URL(appUrl(base + path), window.location.origin);
      if (!url.pathname.startsWith(appUrl(base + "/"))) throw new Error("Invalid project path");
      return api<T>(base + path, { ...init, redirect: "error" });
    },
  };
}

const ProjectContext = createContext<ReturnType<typeof projectClient> | null>(null);

export function useMockProject() {
  const project = useContext(ProjectContext);
  if (!project) throw new Error("No active mock project");
  return project;
}

export function MockWorkspace({ children }: { children: (controls: ReactNode, endpoint: string) => ReactNode }) {
  const { locale, t, settings, saveSetting } = usePreferences();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const settingKey = "mock-active-project";
  const selectedProjectId = settings[settingKey] ?? "";
  const [projects, setProjects] = useState<Project[]>([]);
  const [activeId, setActiveId] = useState("");
  const [mode, setMode] = useState<"create" | "rename" | null>(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const labels = locale === "zh-CN" ? ["项目", "新建项目", "重命名项目"] :
    locale === "zh-TW" ? ["專案", "新增專案", "重新命名專案"] : ["Project", "New project", "Rename project"];

  useEffect(() => {
    const controller = new AbortController();
    api<{ data: Project[] }>("/api/projects", { signal: controller.signal })
      .then(({ data }) => {
        if (controller.signal.aborted) return;
        setProjects(data);
        const selected = data.find((p) => p.id === selectedProjectId)?.id ?? data[0].id;
        setActiveId(selected);
        if (selectedProjectId !== selected) saveSetting(settingKey, selected);
      })
      .catch((reason) => {
        if (!controller.signal.aborted) setError(String(reason));
      });
    return () => controller.abort();
  }, [settingKey, selectedProjectId, saveSetting]);

  const active = projects.find((p) => p.id === activeId);
  if (error) return <Alert color="red">{error}</Alert>;
  if (!active) return <Center h="100dvh"><Loader /></Center>;

  function select(id: string | null) {
    if (!id || id === activeId) return;
    saveSetting(settingKey, id);
    setActiveId(id);
    if (pathname.startsWith("/mocks/")) navigate("/mocks", { replace: true });
  }

  async function save(name: string) {
    if (!mode || saving) return;
    setSaving(true);
    try {
      const create = mode === "create";
      const { data } = await api<{ data: Project }>(create ? "/api/projects" : "/api/projects/" + activeId, {
        method: create ? "POST" : "PUT",
        body: JSON.stringify({ name: name.trim() }),
      });
      setProjects((list) => create ? [...list, data] : list.map((p) => p.id === data.id ? data : p));
      select(data.id);
      setMode(null);
    } catch (reason) {
      toast.error(reason instanceof Error ? reason.message : t("common.saveFailed"));
    } finally {
      setSaving(false);
    }
  }

  const controls = (
    <Stack gap={4} mb="md">
      <Select
        allowDeselect={false}
        aria-label={labels[0]}
        value={activeId}
        data={projects.map((p) => ({ value: p.id, label: p.name }))}
        onChange={select}
      />
      <Group gap={4} justify="space-between" wrap="nowrap">
        <Group gap={4}>
          <ActionIcon variant="subtle" title={labels[1]} aria-label={labels[1]} onClick={() => setMode("create")}>
            <Plus size={16} />
          </ActionIcon>
          <ActionIcon variant="subtle" title={labels[2]} aria-label={labels[2]} onClick={() => setMode("rename")}>
            <Pencil size={16} />
          </ActionIcon>
        </Group>
        <ProjectId key={active.id} id={active.id} />
      </Group>
      <PromptDialog open={mode !== null} onOpenChange={() => { if (!saving) setMode(null); }}
        title={mode === "create" ? labels[1] : labels[2]} initialValue={mode === "rename" ? active.name : ""}
        submitLabel={mode === "create" ? labels[1] : labels[2]} onSubmit={save} />
    </Stack>
  );
  const client = projectClient(activeId);
  return (
    <ProjectContext.Provider key={activeId} value={client}>
      {children(controls, client.endpoint)}
    </ProjectContext.Provider>
  );
}
