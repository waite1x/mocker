import { notifications } from "@mantine/notifications";

export const toast = {
  success: (message: string) => notifications.show({ message, color: "teal" }),
  error: (message: string) => notifications.show({ message, color: "red" }),
};
