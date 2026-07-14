import api from "./api";
import {
  Ticket,
  CreateTicketInput,
  UpdateTicketInput,
  TicketListResponse,
  TicketHistory,
} from "../types/ticket";

// Helper to transform date string to ISO timestamp
const transformDateToISO = (dateString?: string): string | undefined => {
  if (!dateString) return undefined;
  try {
    const date = new Date(dateString);
    return date.toISOString();
  } catch {
    return dateString;
  }
};

interface ApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
}

export const ticketService = {
  async getTickets(params?: {
    page?: number;
    limit?: number;
    status?: string | string[];
    ticketType?: string;
    priority?: string | string[];
    search?: string;
    ticketId?: number;
    assignedTo?: number | number[];
    customerName?: string;
    projectName?: string;
    companyName?: string | string[];
    fromDate?: string;

    toDate?: string;
    dueFilter?: string;

    sortBy?: string;
    sortOrder?: "ASC" | "DESC";
  }): Promise<TicketListResponse> {
    const queryParams: Record<
      string,
      string | number | Array<string | number>
    > = {};

    const normalizeStringFilter = (value?: string | string[]) => {
      if (value === undefined) {
        return undefined;
      }
      if (Array.isArray(value)) {
        const normalized = value
          .map((item) => item?.toString().trim())
          .filter((item) => item !== "");
        return normalized.length > 0 ? normalized : undefined;
      }
      const trimmed = value.toString().trim();
      return trimmed !== "" ? trimmed : undefined;
    };

    const normalizeNumberFilter = (value?: number | number[]) => {
      if (value === undefined) {
        return undefined;
      }
      if (Array.isArray(value)) {
        const normalized = value.filter((item) => typeof item === "number");
        return normalized.length > 0 ? normalized : undefined;
      }
      return value;
    };

    // =====================================
    // PAGINATION
    // =====================================

    if (params?.page !== undefined) {
      queryParams.page = params.page;
    }

    if (params?.limit !== undefined) {
      queryParams.pageSize = params.limit;
    }

    // =====================================
    // FILTERS
    // =====================================

    const statusParam = normalizeStringFilter(params?.status);
    if (statusParam !== undefined) {
      queryParams.status = statusParam;
    }

    if (params?.ticketType) {
      queryParams.ticketType = params.ticketType;
    }

    const priorityParam = normalizeStringFilter(params?.priority);
    if (priorityParam !== undefined) {
      queryParams.priority = priorityParam;
    }

    if (params?.search) {
      queryParams.search = params.search;
    }

    // =====================================
    // TICKET ID FILTER
    // =====================================

    if (params?.ticketId !== undefined) {
      queryParams.ticketId = params.ticketId;
    }

    // =====================================
    // CUSTOMER NAME FILTER
    // =====================================

    if (params?.customerName) {
      queryParams.customerName = params.customerName;
    }

    // =====================================
    // PROJECT NAME FILTER
    // =====================================

    if (params?.projectName) {
      queryParams.projectName = params.projectName;
    }

    // =====================================
    // COMPANY NAME FILTER
    // =====================================

    const companyNameParam = normalizeStringFilter(params?.companyName);
    if (companyNameParam !== undefined) {
      queryParams.companyName = companyNameParam;
    }

    // =====================================
    // ASSIGNED TO FILTER
    // =====================================

    const assignedToParam = normalizeNumberFilter(params?.assignedTo);
    if (assignedToParam !== undefined) {
      queryParams.assignedTo = assignedToParam;
    }

    // =====================================
    // SORTING
    // =====================================

    if (params?.sortBy) {
      queryParams.sortBy = params.sortBy;
    }

    if (params?.sortOrder) {
      queryParams.sortOrder = params.sortOrder;
    }

    // =====================================
    // FROM DATE FILTER
    // =====================================

    if (params?.fromDate) {
      queryParams.fromDate = params.fromDate;
    }

    // =====================================
    // TO DATE FILTER
    // =====================================

    if (params?.toDate) {
      queryParams.toDate = params.toDate;
    }

    // =====================================
    // DUE FILTER
    // =====================================

    if (params?.dueFilter && params.dueFilter !== "All") {
      queryParams.dueFilter = params.dueFilter;
    }

    // =====================================
    // API CALL
    // =====================================

    const response = await api.get<TicketListResponse>("/tickets", queryParams);

    return response;
  },

  async getTicketById(id: number): Promise<Ticket> {
    const response = await api.get<ApiResponse<Ticket>>(`/tickets/${id}`);
    return response.data;
  },

  async createTicket(data: CreateTicketInput): Promise<Ticket> {
    // Transform the data to match backend expectations
    const transformedData = {
      ...data,
      due_date: transformDateToISO(data.due_date),
    };
    const response = await api.post<ApiResponse<Ticket>>(
      "/tickets",
      transformedData,
    );
    return response.data;
  },

  async updateTicket(id: number, data: UpdateTicketInput): Promise<Ticket> {
    // Transform the data to match backend expectations
    const transformedData = {
      ...data,
      due_date: transformDateToISO(data.due_date),
    };
    const response = await api.put<ApiResponse<Ticket>>(
      `/tickets/${id}`,
      transformedData,
    );
    return response.data;
  },

  async deleteTicket(id: number): Promise<void> {
    await api.delete(`/tickets/${id}`);
  },

  async getTicketHistory(ticketId: number): Promise<TicketHistory[]> {
    const response = await api.get<ApiResponse<TicketHistory[]>>(
      `/tickets/history/${ticketId}`,
    );

    return response.data;
  },

  async exportTickets(params?: {
    page?: number;
    limit?: number;
    status?: string | string[];
    priority?: string | string[];
    ticketType?: string;
    ticketId?: number;
    companyName?: string | string[];
    customerName?: string;
    projectName?: string;
    assignedTo?: number | number[];
    search?: string;
    fromDate?: string;
    toDate?: string;
    sortBy?: string;
    sortOrder?: "ASC" | "DESC";
    dueFilter?: string;
  }): Promise<Blob> {
    const queryParams: Record<
      string,
      string | number | Array<string | number>
    > = {};

    const normalizeStringFilter = (value?: string | string[]) => {
      if (value === undefined) {
        return undefined;
      }
      if (Array.isArray(value)) {
        const normalized = value
          .map((item) => item?.toString().trim())
          .filter((item) => item !== "");
        return normalized.length > 0 ? normalized : undefined;
      }
      const trimmed = value.toString().trim();
      return trimmed !== "" ? trimmed : undefined;
    };

    const normalizeNumberFilter = (value?: number | number[]) => {
      if (value === undefined) {
        return undefined;
      }
      if (Array.isArray(value)) {
        const normalized = value.filter((item) => typeof item === "number");
        return normalized.length > 0 ? normalized : undefined;
      }
      return value;
    };

    if (params?.page !== undefined) {
      queryParams.page = params.page;
    }

    if (params?.limit !== undefined) {
      queryParams.pageSize = params.limit;
    }

    const statusParam = normalizeStringFilter(params?.status);
    if (statusParam !== undefined) {
      queryParams.status = statusParam;
    }

    const priorityParam = normalizeStringFilter(params?.priority);
    if (priorityParam !== undefined) {
      queryParams.priority = priorityParam;
    }

    if (params?.ticketType) {
      queryParams.ticketType = params.ticketType;
    }

    if (params?.ticketId !== undefined) {
      queryParams.ticketId = params.ticketId;
    }

    if (params?.customerName) {
      queryParams.customerName = params.customerName;
    }

    const companyNameParam = normalizeStringFilter(params?.companyName);
    if (companyNameParam !== undefined) {
      queryParams.companyName = companyNameParam;
    }

    if (params?.projectName) {
      queryParams.projectName = params.projectName;
    }

    const assignedToParam = normalizeNumberFilter(params?.assignedTo);
    if (assignedToParam !== undefined) {
      queryParams.assignedTo = assignedToParam;
    }

    if (params?.search) {
      queryParams.search = params.search;
    }

    if (params?.fromDate) {
      queryParams.fromDate = params.fromDate;
    }

    if (params?.toDate) {
      queryParams.toDate = params.toDate;
    }

    if (params?.sortBy) {
      queryParams.sortBy = params.sortBy;
    }

    if (params?.sortOrder) {
      queryParams.sortOrder = params.sortOrder;
    }

    return api.get<Blob>("/tickets/export", queryParams, "blob");
  },
};
