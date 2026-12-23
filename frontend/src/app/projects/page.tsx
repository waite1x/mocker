import { ActionIcon, Block, Flexbox, Text } from "@lobehub/ui";
import { Button } from "@lobehub/ui";
import { useEffect, useState } from "react";
import {
  TableRoot,
  TableContainer,
  TableScroll,
  TableElement,
  TableHeader,
  TableRow,
  TableHeaderCell,
  TableBody,
  TableCell,
} from "@lobehub/ui";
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
    api<{ data: Project[] }>("/api/projects")
      .then(({ data }) => {
        if (mounted) setProjects(data);
      })
      .catch((error) => toast.error(error instanceof Error ? error.message : t("common.failedLoad")));
    return () => {
      mounted = false;
    };
  }, [setProjects, t]);

  async function save(name: string) {
    if (!prompt || saving || !name.trim()) return;
    const project = prompt.project;
    const normalizedName = name.trim().toLowerCase();
    if (
      projects.some((item) => item.id !== project?.id && item.name.trim().toLowerCase() === normalizedName)
    ) {
      toast.error(
        locale === "zh-CN"
          ? "项目名称已存在"
          : locale === "zh-TW"
            ? "專案名稱已存在"
            : "Project name already exists",
      );
      return;
    }
    setSaving(true);
    try {
      const { data } = await api<{ data: Project }>(
        project ? `/api/projects/${encodeURIComponent(project.id)}` : "/api/projects",
        {
          method: project ? "PUT" : "POST",
          body: JSON.stringify({ name: name.trim() }),
        },
      );
      const next = project
        ? projects.map((item) => (item.id === data.id ? data : item))
        : [...projects, data];
      setProjects(next);
      if (!project) setActiveProjectId(data.id);
      setPrompt(null);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.saveFailed"));
    } finally {
      setSaving(false);
    }
  }

  async function remove() {
    if (!deleting) return;
    try {
      await api(`/api/projects/${encodeURIComponent(deleting.id)}`, { method: "DELETE" });
      const next = projects.filter((item) => item.id !== deleting.id);
      setProjects(next);
      if (activeProjectId === deleting.id && next[0]) setActiveProjectId(next[0].id);
      setDeleting(null);
      toast.success(
        locale === "zh-CN" ? "项目已删除" : locale === "zh-TW" ? "專案已刪除" : "Project deleted",
      );
    } catch (error) {
      toast.error(error instanceof Error ? error.message : deleteLabel);
    }
  }

  return (
    <>
      <PageHeading
        title={title}
        actions={
          <Button icon={<Plus size={16} />} onClick={() => setPrompt({})}>
            {createLabel}
          </Button>
        }
      />
      <Block padding={16} variant="outlined">
        <TableRoot hoverable>
          <TableContainer>
            <TableScroll className="overflow-x-auto">
              <TableElement>
                <TableHeader>
                  <TableRow>
                    <TableHeaderCell>{nameLabel}</TableHeaderCell>
                    <TableHeaderCell>Project ID</TableHeaderCell>
                    <TableHeaderCell />
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {projects.map((project) => (
                    <TableRow key={project.id}>
                      <TableCell>
                        <Flexbox horizontal align="center" wrap="wrap" gap={8}>
                          <Text>{project.name}</Text>
                          {project.id === activeProjectId && (
                            <Text fontSize={12} type="secondary">
                              {locale === "zh-CN" ? "当前" : locale === "zh-TW" ? "目前" : "Current"}
                            </Text>
                          )}
                        </Flexbox>
                      </TableCell>
                      <TableCell>
                        <Text fontSize={14} className="font-mono">
                          {project.id}
                        </Text>
                      </TableCell>
                      <TableCell>
                        <Flexbox horizontal align="center" wrap="wrap" justify="end" gap={8}>
                          <ActionIcon
                            aria-label={editLabel}
                            title={editLabel}
                            onClick={() => setPrompt({ project })}
                            icon={<Pencil size={16} />}
                          />
                          <ActionIcon
                            aria-label={deleteLabel}
                            title={deleteLabel}
                            onClick={() => setDeleting(project)}
                            icon={<Trash2 size={16} />}
                          />
                        </Flexbox>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </TableElement>
            </TableScroll>
          </TableContainer>
        </TableRoot>
      </Block>
      <PromptDialog
        open={prompt !== null}
        onOpenChange={(open) => {
          if (!open && !saving) setPrompt(null);
        }}
        title={prompt?.project ? editLabel : createLabel}
        initialValue={prompt?.project?.name ?? ""}
        submitLabel={locale === "zh-CN" ? "保存" : locale === "zh-TW" ? "儲存" : "Save"}
        onSubmit={save}
      />
      <ConfirmDialog
        open={deleting !== null}
        onOpenChange={(open) => {
          if (!open) setDeleting(null);
        }}
        title={deleteLabel}
        description={
          locale === "zh-CN"
            ? `确定删除项目“${deleting?.name ?? ""}”？该项目中的 Mock API、请求记录和 HTTP Request 数据都会删除。`
            : locale === "zh-TW"
              ? `確定刪除專案「${deleting?.name ?? ""}」？其中的 Mock API、請求記錄及 HTTP Request 資料都會刪除。`
              : `Delete project “${deleting?.name ?? ""}”? Its Mock APIs, request logs, and HTTP Request data will be deleted.`
        }
        confirmLabel={t("common.delete")}
        destructive
        onConfirm={() => void remove()}
      />
    </>
  );
}
