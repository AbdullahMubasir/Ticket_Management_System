import React from "react";

import { Ticket } from "../../types/ticket";
import { FAQ } from "../../types/faq";

interface Props {
  loading: boolean;

  showFAQ: boolean;

  tickets: Ticket[];

  faqs: FAQ[];

  onCreateTag: (ticket: Ticket) => void;
}

const FAQTable: React.FC<Props> = ({
  loading,
  showFAQ,
  tickets,
  faqs,
  onCreateTag,
}) => {
  if (loading) {
    return <div className="loading-container">Loading...</div>;
  }

  if (!showFAQ && tickets.length === 0) {
    return <div className="empty-state">No tickets found.</div>;
  }

  if (showFAQ && (!faqs || faqs.length === 0)) {
    return <div className="empty-state">No FAQ Tags found.</div>;
  }

  return (
    <div className="table-wrapper">
      <table className="reports-table">
        <colgroup>
          {!showFAQ ? (
            <>
              <col style={{ width: "22%" }} />
              <col style={{ width: "46%" }} />
              <col style={{ width: "22%" }} />
              <col style={{ width: "10%" }} />
            </>
          ) : (
            <>
              <col style={{ width: "22%" }} />
              <col style={{ width: "38%" }} />
              <col style={{ width: "25%" }} />
              <col style={{ width: "15%" }} />
            </>
          )}
        </colgroup>

        <thead>
          {!showFAQ ? (
            <tr>
              <th>Title</th>

              <th>Description</th>

              <th>Resolution</th>

              <th>Action</th>
            </tr>
          ) : (
            <tr>
              <th>Title</th>

              <th>Description</th>

              <th>Resolution</th>

              <th>Tag</th>
            </tr>
          )}
        </thead>

        <tbody>
          {!showFAQ
            ? tickets.map((ticket) => (
                <tr key={ticket.ticketId}>
                  <td>{ticket.title}</td>

                  <td>{ticket.description || "-"}</td>

                  <td>{ticket.remarks || "-"}</td>

                  <td>
                    <button
                      className="create-tag-btn"
                      onClick={() => onCreateTag(ticket)}
                    >
                      Create FAQ
                    </button>
                  </td>
                </tr>
              ))
            : (faqs ?? []).map((faq) => (
                <tr key={faq.faqTagId}>
                  <td>{faq.title}</td>

                  <td>{faq.description || "-"}</td>

                  <td>{faq.resolution || "-"}</td>

                  <td>
                    <span className="tag-badge">{faq.tag}</span>
                  </td>
                </tr>
              ))}
        </tbody>
      </table>
    </div>
  );
};

export default FAQTable;
