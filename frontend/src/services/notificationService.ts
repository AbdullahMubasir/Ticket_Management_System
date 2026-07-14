import api from "./api";

import { Notification } from "../types/notification";

interface ApiResponse<T> {
  success: boolean;
  data: T;
}

export const notificationService = {

  // ===============================
  // GET NOTIFICATIONS
  // ===============================

  async getNotifications(): Promise<Notification[]> {

    const response =
      await api.get<ApiResponse<Notification[]>>(
        "/notifications"
      );

    return response.data;
  },

  // ===============================
  // MARK AS READ
  // ===============================

  async markAsRead(
    notificationId: number
  ): Promise<void> {

    await api.put(
      `/notifications/${notificationId}/read`
    );
  },

};