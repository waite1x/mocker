import { Alert, Center, Spin } from "@lobehub/ui";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { api } from "@/lib/client-api";
import { appUrl, mockServicePath } from "@/lib/utils";
import { usePreferences } from "@/lib/preferences";

type Project = { id: string; name: string };

function projectClient(id: string) {
  const base = "/api/projects/" + encodeURIComponent(id);
  return {
    serviceUrl: window.location.origin + mockServicePath(id),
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

export function MockWorkspace({ children }: { children: ReactNode }) {
  const { activeProjectId, setActiveProjectId, projects, setProjects } = usePreferences();
  const [activeId, setActiveId] = useState(activeProjectId);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    if (projects.length) {
      setActiveId(projects.some((p) => p.id === activeProjectId) ? activeProjectId : projects[0].id);
      if (!projects.some((p) => p.id === activeProjectId)) setActiveProjectId(projects[0].id);
      return () => controller.abort();
    }
    api<{ data: Project[] }>("/api/projects", { signal: controller.signal })
      .then(({ data }) => {
        if (controller.signal.aborted) return;
        setProjects(data);
        const selected = data.find((p) => p.id === activeProjectId)?.id ?? data[0].id;
        setActiveId(selected);
        if (activeProjectId !== selected) setActiveProjectId(selected);
      })
      .catch((reason) => {
        if (!controller.signal.aborted) setError(String(reason));
      });
    return () => controller.abort();
  }, [projects, activeProjectId, setProjects, setActiveProjectId]);

  const active = projects.find((p) => p.id === activeId);
  if (error) return <Alert type="error" title={error} />;
  if (!active)
    return (
      <Center height="100dvh">
        <Spin />
      </Center>
    );

  const client = projectClient(activeId);
  return (
    <ProjectContext.Provider key={activeId} value={client}>
      {children}
    </ProjectContext.Provider>
  );
}
