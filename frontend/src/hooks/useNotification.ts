import { useAppDispatch, useAppSelector } from "./useRedux";

import {

  fetchNotifications,

  markNotificationRead,

} from "../store/slices/notificationSlice";

export const useNotification = () => {

  const dispatch = useAppDispatch();

  const {

    notifications = [],

    loading,

    error,

  } = useAppSelector(

    state => state.notifications

  );

  return {

    notifications,

    loading,

    error,

    unreadCount:

      notifications.filter(

        n => !n.isRead

      ).length,

    fetchNotifications: () =>

      dispatch(

        fetchNotifications()

      ),

    markNotificationRead: (

      id: number

    ) =>

      dispatch(

        markNotificationRead(id)

      ),

  };

};