import { useEffect, useState } from "react";
import { ActionIcon, Button, Card, Group, Table, Text } from "@mantine/core";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { api } from "@/lib/client-api";
import { usePreferences } from "@/lib/preferences";
import { PageHeading } from "@/components/page-heading";
import { ConfirmDialog, PromptDialog } from "@/components/managed-dialog";
import { toast } from "@/components/toast";

type Project = { id: string; name: string };

export default function ProjectsPage() {
  const { locale, t, projects, setProjects, activeProjectId, setActiveProjectId } = usePreferences();
  const [prompt, setPrompt] = useState<{ project?: Project } | null>(null);
  const [deleting, setDeleting] = useState<Project | null>(null);
  const [saving, setSaving] = useState(false);
  const title = locale === "zh-CN" ? "项目管理" : locale === "zh-TW" ? "專案管理" : "Projects";
  const createLabel = locale === "zh-CN" ? "新建项目" : locale === "zh-TW" ? "新增專案" : "New project";
  const editLabel = locale === "zh-CN" ? "编辑项目" : locale === "zh-TW" ? "編輯專案" : "Edit project";
  const deleteLabel = locale === "zh-CN" ? "删除项目" : locale === "zh-TW" ? "刪除專案" : "Delete project";
  const nameLabel = locale === "zh-CN" ? "名称" : locale === "zh-TW" ? "名稱" : "Name";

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
      toast.error(locale === "zh-CN" ? "项目名称已存在" : locale === "zh-TW" ? "專案名稱已存在" : "Project name already exists");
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
      toast.success(locale === "zh-CN" ? "项目已删除" : locale === "zh-TW" ? "專案已刪除" : "Project deleted");
    } catch (error) {
      toast.error(error instanceof Error ? error.message : deleteLabel);
    }
  }

  return <>
    <PageHeading title={title} actions={<Button leftSection={<Plus size={16} />} onClick={() => setPrompt({})}>{createLabel}</Button>} />
    <Card withBorder>
      <Table highlightOnHover>
        <Table.Thead><Table.Tr><Table.Th>{nameLabel}</Table.Th><Table.Th>Project ID</Table.Th><Table.Th /></Table.Tr></Table.Thead>
        <Table.Tbody>{projects.map((project) => <Table.Tr key={project.id}>
          <Table.Td><Group gap="xs"><Text>{project.name}</Text>{project.id === activeProjectId && <Text size="xs" c="dimmed">{locale === "zh-CN" ? "当前" : locale === "zh-TW" ? "目前" : "Current"}</Text>}</Group></Table.Td>
          <Table.Td><Text size="sm" ff="monospace">{project.id}</Text></Table.Td>
          <Table.Td><Group justify="end" gap="xs">
            <ActionIcon variant="subtle" aria-label={editLabel} title={editLabel} onClick={() => setPrompt({ project })}><Pencil size={16} /></ActionIcon>
            <ActionIcon variant="subtle" color="red" aria-label={deleteLabel} title={deleteLabel} onClick={() => setDeleting(project)}><Trash2 size={16} /></ActionIcon>
          </Group></Table.Td>
        </Table.Tr>)}</Table.Tbody>
      </Table>
    </Card>
    <PromptDialog open={prompt !== null} onOpenChange={(open) => { if (!open && !saving) setPrompt(null); }}
      title={prompt?.project ? editLabel : createLabel} initialValue={prompt?.project?.name ?? ""}
      submitLabel={locale === "zh-CN" ? "保存" : locale === "zh-TW" ? "儲存" : "Save"} onSubmit={save} />
    <ConfirmDialog open={deleting !== null} onOpenChange={(open) => { if (!open) setDeleting(null); }} title={deleteLabel}
      description={locale === "zh-CN" ? `确定删除项目“${deleting?.name ?? ""}”？该项目中的 Mock API、请求记录和 HTTP Request 数据都会删除。` : locale === "zh-TW" ? `確定刪除專案「${deleting?.name ?? ""}」？其中的 Mock API、請求記錄及 HTTP Request 資料都會刪除。` : `Delete project “${deleting?.name ?? ""}”? Its Mock APIs, request logs, and HTTP Request data will be deleted.`}
      confirmLabel={t("common.delete")} destructive onConfirm={() => void remove()} />
  </>;
}
