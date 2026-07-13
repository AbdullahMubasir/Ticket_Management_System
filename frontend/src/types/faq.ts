export interface FAQ {
  faqTagId: number;

  ticketId: number;

  companyId?: number;

  projectName?: string;

  title: string;

  description?: string;

  resolution?: string;

  tag: string;

  createdBy?: number;

  createdAt: string;
}

export interface CreateFAQInput {
  ticketId: number;

  tag: string;
}

export interface FAQFilter {
  companyId?: number;

  projectName?: string;

  tag?: string;
}

export interface FAQListResponse {
  success: boolean;
  data: FAQ[];
}