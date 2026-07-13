import { createSlice, createAsyncThunk } from "@reduxjs/toolkit";
import { ticketService } from "../../services/ticketService";
import { TicketHistory } from "../../types/ticket";

interface TicketHistoryState {
  history: TicketHistory[];
  loading: boolean;
  error: string | null;
}

const initialState: TicketHistoryState = {
  history: [],
  loading: false,
  error: null,
};

export const fetchTicketHistory = createAsyncThunk<
  TicketHistory[],
  number
>(
  "ticketHistory/fetchTicketHistory",
  async (ticketId, { rejectWithValue }) => {
    try {
      return await ticketService.getTicketHistory(ticketId);
    } catch (error: any) {
      return rejectWithValue(
        error.message || "Failed to fetch ticket history"
      );
    }
  }
);

const ticketHistorySlice = createSlice({
  name: "ticketHistory",
  initialState,
  reducers: {
    clearTicketHistory(state) {
      state.history = [];
      state.error = null;
    },
  },
  extraReducers: (builder) => {
    builder

      .addCase(fetchTicketHistory.pending, (state) => {
        state.loading = true;
        state.error = null;
      })

      .addCase(fetchTicketHistory.fulfilled, (state, action) => {
        state.loading = false;
        state.history = action.payload;
      })

      .addCase(fetchTicketHistory.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      });
  },
});

export const { clearTicketHistory } =
  ticketHistorySlice.actions;

export default ticketHistorySlice.reducer;