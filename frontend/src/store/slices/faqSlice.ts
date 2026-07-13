import { createSlice, createAsyncThunk, PayloadAction } from "@reduxjs/toolkit";

import { faqService } from "../../services/faqService";

import {
  FAQ,
  CreateFAQInput,
  FAQFilter,
  FAQListResponse,
} from "../../types/faq";

interface FAQState {
  faqs: FAQ[];
  loading: boolean;
  error: string | null;
  filters: FAQFilter;
}

const initialState: FAQState = {
  faqs: [],
  loading: false,
  error: null,
  filters: {},
};

// ======================================
// GET FAQ TAGS
// ======================================

export const fetchFAQTags = createAsyncThunk<
  FAQListResponse,
  FAQFilter | undefined
>(
  "faq/fetchFAQTags",
  async (filters, { rejectWithValue }) => {
    try {
      return await faqService.getFAQTags(filters);
    } catch (error: any) {
      return rejectWithValue(
        error.message || "Failed to fetch FAQ tags",
      );
    }
  }
);

// ======================================
// CREATE FAQ TAG
// ======================================

export const createFAQTag = createAsyncThunk<
  FAQ,
  CreateFAQInput
>(
  "faq/createFAQTag",
  async (data, { rejectWithValue }) => {
    try {
      return await faqService.createFAQTag(data);
    } catch (error: any) {
      return rejectWithValue(
        error.message || "Failed to create FAQ tag",
      );
    }
  }
);

const faqSlice = createSlice({
  name: "faq",

  initialState,

  reducers: {
    setFilters: (
      state,
      action: PayloadAction<FAQFilter>,
    ) => {
      state.filters = {
        ...state.filters,
        ...action.payload,
      };
    },

    clearError(state) {
      state.error = null;
    },
  },

  extraReducers: (builder) => {

    // ======================================
    // FETCH FAQ TAGS
    // ======================================

    builder
      .addCase(fetchFAQTags.pending, (state) => {
        state.loading = true;
        state.error = null;
      })

      .addCase(fetchFAQTags.fulfilled, (state, action) => {
        state.loading = false;
        state.faqs = action.payload.data ?? [];
      })

      .addCase(fetchFAQTags.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      })

      // ======================================
      // CREATE FAQ TAG
      // ======================================

      .addCase(createFAQTag.pending, (state) => {
        state.loading = true;
        state.error = null;
      })

      .addCase(createFAQTag.fulfilled, (state, action) => {
        state.loading = false;

        state.faqs.unshift(action.payload);
      })

      .addCase(createFAQTag.rejected, (state, action) => {
        state.loading = false;
        state.error = action.payload as string;
      });

  },
});

export const {
  setFilters,
  clearError,
} = faqSlice.actions;

export default faqSlice.reducer;