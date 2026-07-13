import React, { useEffect, useState } from "react";

import { useTicket } from "../../hooks/useTicket";
import { useFAQ } from "../Faq/useFaq";

import { companyService } from "../../services/companyService";

import MultiSelect from "../../components/common/MultiSelect/MultiSelect";

import FAQTable from "../Faq/FaqTable";
import CreateFAQModal from "../Faq/CreateFaqModel";

import { Company } from "../../types/company";
import { Ticket } from "../../types/ticket";

import "./FAQ.css";

interface FAQFilters {
  companyName: string[];
  projectName: string;
  tag: string;
}

interface PaginationState {
  page: number;
  limit: number;
  totalItems: number;
  totalPages: number;
}

const FAQ: React.FC = () => {
  const { tickets, loading: ticketLoading, pagination, fetchTickets } = useTicket();

  const { faqs, loading: faqLoading, fetchFAQTags } = useFAQ();

  const [companies, setCompanies] = useState<Company[]>([]);

  const [filters, setFilters] = useState<FAQFilters>({
    companyName: [],
    projectName: "",
    tag: "",
  });

  const [localPagination, setLocalPagination] = useState<PaginationState>({
      page: 1,
      limit: 10,
      totalItems: 0,
      totalPages: 0,
    });

  const [showFAQ, setShowFAQ] = useState(false);

  const [selectedTicket, setSelectedTicket] = useState<Ticket | null>(null);

  const totalPages = Math.ceil(
  localPagination.totalItems /
    localPagination.limit
);

  // ----------------------------
  // Load Companies
  // ----------------------------

  useEffect(() => {
    const loadCompanies = async () => {
      const data = await companyService.getCompanies();

      setCompanies(data);
    };

    loadCompanies();
  }, []);

  // ----------------------------
  // Load Tickets
  // ----------------------------
useEffect(() => {
  if (showFAQ) return;

  fetchTickets({
    page: localPagination.page,

    limit: localPagination.limit,

    companyName:
      filters.companyName.length > 0
        ? filters.companyName
        : undefined,

    projectName:
      filters.projectName || undefined,
  });

}, [
  showFAQ,
  filters.companyName,
  filters.projectName,
  localPagination.page,
  localPagination.limit,
]);

useEffect(() => {
  if (pagination) {
    setLocalPagination({
      page: pagination.page,
      limit: pagination.limit,
      totalItems: pagination.totalItems,
      totalPages: pagination.totalPages,
    });
  }
}, [pagination]);

const handlePageChange = (page: number) => {
  setLocalPagination((prev) => ({
    ...prev,
    page,
  }));
};

const handleLimitChange = (limit: number) => {
  setLocalPagination((prev) => ({
    ...prev,
    limit,
    page: 1,
  }));
};

  // ----------------------------
  // Load FAQs
  // ----------------------------

  useEffect(() => {
    if (!showFAQ) return;

    fetchFAQTags({
      companyId: undefined,

      projectName: filters.projectName || undefined,

      tag: filters.tag || undefined,
    });
  }, [showFAQ, filters.projectName, filters.tag]);

  const projectOptions = [
    "Rethink POS",
    "Intellectual POS",
    "Eway Addon",
    "Retail Addon",
    "Item Upload Addon",
    "SAP",
    "Sellerkit",
    "WMS",
    "Software Development",
    "Application  Development",
    "Bulk Upload Addon",
    "Btrans",
    "CRM eServe",
    "Store Management System",
    "Waresmart",
    "Verifyt",
    "Delivryt",
    "Bajaj Integration",
    "Sony EDI Integration",
    "LG EDI Integration",
    "HDB Integration",
    "IDFC Integration",
    "Whatsapp Integration",
    "Sellerkit Pos",
    "Inventory Tool",
    "Others",
  ];

  return (
    <div className="faq-container">
      <div className="faq-header">
        <h1>FAQ</h1>
      </div>

      {/* Filters */}

      <div className="faq-filters">
        <div className="filter-group">
          <label>Company</label>

          <MultiSelect
            id="company"
            name="company"
            options={companies.map((c) => ({
              value: c.companyName,
              label: c.companyName,
            }))}
            selectedValues={filters.companyName}
            placeholder="Company"
            onChange={(_name, values) => {
              setFilters((prev) => ({
                ...prev,
                companyName: values,
              }));
            }}
          />
        </div>

        <div className="filter-group">
          <label htmlFor="projectName">Project</label>

          <select
            id="projectName"
            name="projectName"
            value={filters.projectName}
            onChange={(e) =>
              setFilters((prev) => ({
                ...prev,
                projectName: e.target.value,
              }))
            }
            className="filter-input"
          >
            <option value="">All Projects</option>

            {projectOptions.map((project) => (
              <option key={project} value={project}>
                {project}
              </option>
            ))}
          </select>
        </div>

        {showFAQ && (
          <div className="filter-group">
            <label>Search Tag</label>

            <input
              value={filters.tag}
              onChange={(e) =>
                setFilters((prev) => ({
                  ...prev,

                  tag: e.target.value,
                }))
              }
              className="filter-input"
            />
          </div>
        )}
      </div>

      <div className="faq-actions">
        <button
          className={!showFAQ ? "active" : ""}
          onClick={() => setShowFAQ(false)}
        >
          Tickets
        </button>

        <button
          className={showFAQ ? "active" : ""}
          onClick={() => setShowFAQ(true)}
        >
          List FAQs
        </button>
      </div>

      <FAQTable
        loading={showFAQ ? faqLoading : ticketLoading}
        showFAQ={showFAQ}
        tickets={tickets}
        faqs={faqs}
        onCreateTag={(ticket) => {
          setSelectedTicket(ticket);
        }}
      />

      {/* Show pagination only for Ticket Mode */}
{!showFAQ && (
  <div className="pagination-container">
    <div className="pagination-info">
      <span>
        Showing{" "}
        {tickets.length > 0
          ? (localPagination.page - 1) * localPagination.limit + 1
          : 0}{" "}
        to{" "}
        {(localPagination.page - 1) * localPagination.limit +
          tickets.length}{" "}
        of {localPagination.totalItems} tickets
      </span>

      <div className="limit-selector">
        <label htmlFor="limit">Items per page:</label>

        <select
          id="limit"
          value={localPagination.limit}
          onChange={(e) =>
            handleLimitChange(Number(e.target.value))
          }
          className="limit-select"
        >
          <option value={10}>10</option>
          <option value={25}>25</option>
          <option value={50}>50</option>
          <option value={100}>100</option>
        </select>
      </div>
    </div>

    <div className="pagination-controls">
      <button
        onClick={() => handlePageChange(1)}
        disabled={localPagination.page === 1}
        className="pagination-btn"
      >
        First
      </button>

      <button
        onClick={() =>
          handlePageChange(localPagination.page - 1)
        }
        disabled={localPagination.page === 1}
        className="pagination-btn"
      >
        Previous
      </button>

      <div className="page-numbers">
        {Array.from(
          { length: Math.min(5, totalPages) },
          (_, i) => {
            const pageNum =
              Math.max(1, localPagination.page - 2) + i;

            if (pageNum > totalPages) return null;

            return (
              <button
                key={pageNum}
                onClick={() =>
                  handlePageChange(pageNum)
                }
                className={`page-btn ${
                  pageNum === localPagination.page
                    ? "active"
                    : ""
                }`}
              >
                {pageNum}
              </button>
            );
          }
        )}
      </div>

      <button
        onClick={() =>
          handlePageChange(localPagination.page + 1)
        }
        disabled={
          localPagination.page >= totalPages
        }
        className="pagination-btn"
      >
        Next
      </button>

      <button
        onClick={() => handlePageChange(totalPages)}
        disabled={
          localPagination.page >= totalPages
        }
        className="pagination-btn"
      >
        Last
      </button>
    </div>
  </div>
  )}

      {selectedTicket && (
        <CreateFAQModal
          ticket={selectedTicket}
          onClose={() => setSelectedTicket(null)}
        />
      )}
    </div>
  );
};

export default FAQ;
