import apiClient from "./api";

import {
  FAQFilter,
  FAQListResponse,
  FAQ,
  CreateFAQInput,
} from "../types/faq";

class FAQService {

 async getFAQTags(filters?: FAQFilter): Promise<FAQListResponse> {

  const params: Record<string, string | number> = {};

  if (filters?.companyId) {
    params.companyId = filters.companyId;
  }

  if (filters?.projectName) {
    params.projectName = filters.projectName;
  }

  if (filters?.tag) {
    params.tag = filters.tag;
  }

  return apiClient.get<FAQListResponse>(
    "/tickets/get-tags",
    params
  );
}

  async createFAQTag(
    data: CreateFAQInput,
  ): Promise<FAQ> {

    const response =
      await apiClient.post<{
        success: boolean;
        data: FAQ;
      }>(
        "/tickets/faq/:ticketId",
        data,
      );

    return response.data;
  }
}

export const faqService =
  new FAQService();