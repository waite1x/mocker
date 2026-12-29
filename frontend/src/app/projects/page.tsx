import { useEffect, useState } from "react";
import { ActionIcon, Button, Card, Group, Table, Text } from "@mantine/core";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { api } from "@/lib/client-api";
import { usePreferences } from "@/lib/preferences";
import { PageHeading } from "@/components/page-heading";
import { ConfirmDialog, PromptDialog } from "@/components/managed-dialog";
import { toast } from "@/components/toast";
import { NativeTooltip } from "@/components/native-tooltip";

type Project = { id: string; name: string };

export default function ProjectsPage() {
  const { t, projects, setProjects, activeProjectId, setActiveProjectId } = usePreferences();
  const [prompt, setPrompt] = useState<{ project?: Project } | null>(null);
  const [deleting, setDeleting] = useState<Project | null>(null);
  const [saving, setSaving] = useState(false);
  const title = t("projects.title");
  const createLabel = t("projects.create");
  const editLabel = t("projects.edit");
  const deleteLabel = t("projects.delete");
  const nameLabel = t("projects.name");

  useEffect(() => {
    let mounted = true;
    api<{ data: Project[] }>("/api/projects").then(({ data }) => { if (mounted) setProjects(data); })
      .catch((error) => toast.error(error instanceof Error ? error.message : t("common.failedLoad")));
    return () => { mounted = false; };
  }, [setProjects, t]);

  async function save(name: string) {
    if (!prompt || saving || !name.trim()) return;
    const project = prompt.project;
    const normalizedName = name.trim().toLowerCase();
    if (projects.some((item) => item.id !== project?.id && item.name.trim().toLowerCase() === normalizedName)) {
      toast.error(t("projects.duplicateName"));
      return;
    }
    setSaving(true);
    try {
      const { data } = await api<{ data: Project }>(project ? `/api/projects/${encodeURIComponent(project.id)}` : "/api/projects", {
        method: project ? "PUT" : "POST", body: JSON.stringify({ name: name.trim() }),
      });
      const next = project ? projects.map((item) => item.id === data.id ? data : item) : [...projects, data];
      setProjects(next);
      if (!project) setActiveProjectId(data.id);
      setPrompt(null);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.saveFailed"));
    } finally { setSaving(false); }
  }

  async function remove() {
    if (!deleting) return;
    try {
      await api(`/api/projects/${encodeURIComponent(deleting.id)}`, { method: "DELETE" });
      const next = projects.filter((item) => item.id !== deleting.id);
      setProjects(next);
      if (activeProjectId === deleting.id && next[0]) setActiveProjectId(next[0].id);
      setDeleting(null);
      toast.success(t("projects.deleted"));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("projects.deleteFailed"));
    }
  }

  return <>
    <PageHeading title={title} actions={<Button leftSection={<Plus size={16} />} onClick={() => setPrompt({})}>{createLabel}</Button>} />
    <Card withBorder>
      <Table highlightOnHover>
        <Table.Thead><Table.Tr><Table.Th>{nameLabel}</Table.Th><Table.Th>{t("projects.id")}</Table.Th><Table.Th /></Table.Tr></Table.Thead>
        <Table.Tbody>{projects.map((project) => <Table.Tr key={project.id}>
          <Table.Td><Group gap="xs"><Text>{project.name}</Text>{project.id === activeProjectId && <Text size="xs" c="dimmed">{t("projects.current")}</Text>}</Group></Table.Td>
          <Table.Td><Text size="sm" ff="monospace">{project.id}</Text></Table.Td>
          <Table.Td><Group justify="end" gap="xs">
            <NativeTooltip title={editLabel}><ActionIcon variant="subtle" aria-label={editLabel} onClick={() => setPrompt({ project })}><Pencil size={16} /></ActionIcon></NativeTooltip>
            <NativeTooltip title={deleteLabel}><ActionIcon variant="subtle" color="red" aria-label={deleteLabel} onClick={() => setDeleting(project)}><Trash2 size={16} /></ActionIcon></NativeTooltip>
          </Group></Table.Td>
        </Table.Tr>)}</Table.Tbody>
      </Table>
    </Card>
    <PromptDialog autoSave open={prompt !== null} onOpenChange={(open) => { if (!open && !saving) setPrompt(null); }}
      title={prompt?.project ? editLabel : createLabel} initialValue={prompt?.project?.name ?? ""}
      submitLabel={t("projects.save")} onSubmit={save} />
    <ConfirmDialog open={deleting !== null} onOpenChange={(open) => { if (!open) setDeleting(null); }} title={deleteLabel}
      description={t("projects.deleteConfirmation", { name: deleting?.name ?? "" })}
      confirmLabel={t("common.delete")} destructive onConfirm={() => void remove()} />
  </>;
}
