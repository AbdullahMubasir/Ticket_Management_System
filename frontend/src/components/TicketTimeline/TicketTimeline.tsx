import React from "react";
import {
  Calendar,
  CheckCircle,
  Clock,
  FileText,
  MessageCircle,
  Paperclip,
  User,
} from "lucide-react";

import { TicketHistory } from "../../types/ticket";

interface Props {
  history: TicketHistory[];
}

const getIcon = (action: string) => {
  switch (action.toLowerCase()) {
    case "ticket created":
      return <CheckCircle className="w-5 h-5 text-green-600" />;

    case "assignment changed":
      return <User className="w-5 h-5 text-blue-600" />;

    case "status changed":
      return <Clock className="w-5 h-5 text-indigo-600" />;

    case "priority changed":
      return <FileText className="w-5 h-5 text-orange-500" />;

    case "due date changed":
      return <Calendar className="w-5 h-5 text-purple-600" />;

    case "attachment added":
      return <Paperclip className="w-5 h-5 text-gray-600" />;

    case "comment added":
      return <MessageCircle className="w-5 h-5 text-sky-600" />;

    default:
      return <Clock className="w-5 h-5 text-gray-500" />;
  }
};

const TicketTimeline: React.FC<Props> = ({ history }) => {
  if (!(history ?? []).length) {
    return (
      <div
        className="
          mt-6
          border
          rounded-xl
          bg-white
          p-6
          text-center
          text-gray-500
        "
      >
        No activity found.
      </div>
    );
  }

  return (
    <div className="mt-6">
      <h3
        className="
          text-lg
          font-semibold
          mb-4
        "
      >
        Activity Timeline
      </h3>

      <div className="relative border-l-2 border-gray-200 ml-4">
        {history.map((item) => (
          <div
            key={item.historyId}
            className="
              relative
              mb-8
              ml-8
            "
          >
            {/* Timeline Dot */}

            <div
              className="
                absolute
                -left-12
                bg-white
                rounded-full
                p-1
              "
            >
              {getIcon(item.actionType)}
            </div>

            {/* Card */}

            <div
              className="
                border
                rounded-xl
                p-4
                bg-white
                shadow-sm
              "
            >
              <div
                className="
                  flex
                  justify-between
                  items-start
                "
              >
                <div>
                  <h4 className="font-semibold">{item.actionType}</h4>

                  {item.changedByName && (
                    <p className="text-sm text-gray-500">
                      By {item.changedByName}
                    </p>
                  )}
                </div>

                <span
                  className="
                    text-xs
                    text-gray-400
                  "
                >
                  {new Date(item.changedAt).toLocaleString()}
                </span>
              </div>

              {item.actionType === "Assignment Changed" ? (
                <div className="mt-3">
                  <div className="text-sm text-gray-500 mb-2">Assignee</div>

                  <div className="flex items-center gap-4">
                    <div className="flex items-center gap-2">
                      <div
                        className="
            w-8
            h-8
            rounded-full
            bg-red-100
            text-red-600
            flex
            items-center
            justify-center
          "
                      >
                        <User size={16} />
                      </div>

                      <div>
                        <div className="text-xs text-gray-500">Previous</div>

                        <div className="font-medium">
                          {item.oldValue || "Unassigned"}
                        </div>
                      </div>
                    </div>

                    <span className="text-gray-400 text-xl">→</span>

                    <div className="flex items-center gap-2">
                      <div
                        className="
            w-8
            h-8
            rounded-full
            bg-green-100
            text-green-600
            flex
            items-center
            justify-center
          "
                      >
                        <User size={16} />
                      </div>

                      <div>
                        <div className="text-xs text-gray-500">Assigned To</div>

                        <div className="font-medium">
                          {item.newValue || "Unassigned"}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              ) : (
                (item.oldValue || item.newValue) && (
                  <div className="mt-3 text-sm">
                    <div className="text-gray-500">{item.fieldName}</div>

                    <div className="flex items-center gap-3 mt-1">
                      <span className="px-2 py-1 rounded bg-red-50 text-red-600">
                        {item.oldValue || "-"}
                      </span>

                      <span>→</span>

                      <span className="px-2 py-1 rounded bg-green-50 text-green-600">
                        {item.newValue || "-"}
                      </span>
                    </div>
                  </div>
                )
              )}
              {item.remarks && (
                <div
                  className="
                    mt-3
                    text-sm
                    text-gray-600
                  "
                >
                  {item.remarks}
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default TicketTimeline;
