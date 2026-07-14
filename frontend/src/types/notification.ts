export interface Notification {
  notificationId: number;

  ticketId: number;

  title: string;

  message: string;

  notificationType: string;

  isRead: boolean;

  createdAt: string;

  readAt?: string;
}