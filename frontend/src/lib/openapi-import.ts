export type OpenApiImportSource = {
  url: string;
  syncedAt: string;
  managedFolderIds: string[];
  basicAuth?: { username: string; password: string };
};
