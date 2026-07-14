import {
  createSlice,
  createAsyncThunk,
} from "@reduxjs/toolkit";

import { notificationService } from "../../services/notificationService";

import { Notification } from "../../types/notification";

interface NotificationState {
  notifications: Notification[];

  loading: boolean;

  error: string | null;
}

const initialState: NotificationState = {

  notifications: [],

  loading: false,

  error: null,

};

// =====================================
// GET NOTIFICATIONS
// =====================================

export const fetchNotifications =
  createAsyncThunk<

    Notification[],

    void

  >(

    "notifications/fetchNotifications",

    async (_, { rejectWithValue }) => {

      try {

        return await notificationService.getNotifications();

      } catch (error: any) {

        return rejectWithValue(

          error.message ||

          "Failed to fetch notifications"

        );

      }

    }

  );

// =====================================
// MARK AS READ
// =====================================

export const markNotificationRead =
  createAsyncThunk<

    number,

    number

  >(

    "notifications/markNotificationRead",

    async (

      notificationId,

      { rejectWithValue }

    ) => {

      try {

        await notificationService.markAsRead(

          notificationId

        );

        return notificationId;

      } catch (error: any) {

        return rejectWithValue(

          error.message ||

          "Failed to mark notification"

        );

      }

    }

  );

const notificationSlice = createSlice({

  name: "notifications",

  initialState,

  reducers: {

    clearNotificationError(state) {

      state.error = null;

    },

    clearNotifications(state) {

      state.notifications = [];

    },

  },

  extraReducers: (builder) => {

    builder

      // =====================================
      // FETCH
      // =====================================

      .addCase(

        fetchNotifications.pending,

        (state) => {

          state.loading = true;

          state.error = null;

        }

      )

      .addCase(

        fetchNotifications.fulfilled,

        (

          state,

          action

        ) => {

          state.loading = false;

          state.notifications = action.payload ?? [];

        }

      )

      .addCase(

        fetchNotifications.rejected,

        (

          state,

          action

        ) => {

          state.loading = false;

          state.error = action.payload as string;

        }

      )

      // =====================================
      // MARK READ
      // =====================================

      .addCase(

        markNotificationRead.fulfilled,

        (

          state,

          action

        ) => {

          const notification =

            state.notifications.find(

              n =>

                n.notificationId ===

                action.payload

            );

          if (notification) {

            notification.isRead = true;

            notification.readAt =
              new Date().toISOString();

          }

        }

      );

  },

});

export const {

  clearNotificationError,

  clearNotifications,

} = notificationSlice.actions;

export default notificationSlice.reducer;