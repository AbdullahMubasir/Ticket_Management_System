import React, { useState } from "react";

import { useAppDispatch } from "../../hooks/useRedux";

import { createFAQTag } from "../../store/slices/faqSlice";

import { Ticket } from "../../types/ticket";

interface Props {
  ticket: Ticket;
  onClose: () => void;
}

const CreateFAQModal: React.FC<Props> = ({ ticket, onClose }) => {
  const dispatch = useAppDispatch();

  const [tagInput, setTagInput] = useState("");

  const [tags, setTags] = useState<string[]>([]);

  const [loading, setLoading] = useState(false);

  const addTag = () => {

  const value = tagInput.trim();

  if (!value) return;

  if (tags.includes(value)) {
    setTagInput("");
    return;
  }

  setTags(prev => [...prev, value]);

  setTagInput("");

};

const removeTag = (index: number) => {

  setTags(tags.filter((_, i) => i !== index));

};

const handleKeyDown = (
  e: React.KeyboardEvent<HTMLInputElement>
) => {

  if (e.key === "Enter" || e.key === ",") {

    e.preventDefault();

    addTag();

  }

};

const handleCreate = async () => {

  // Include the current input if it's not empty
  let finalTags = [...tags];

  if (tagInput.trim()) {

    if (!finalTags.includes(tagInput.trim())) {

      finalTags.push(tagInput.trim());

    }
  }

  if (finalTags.length === 0) {

    alert("Please enter at least one tag.");

    return;
  }

  try {

    setLoading(true);

    await dispatch(
      createFAQTag({

        ticketId: ticket.ticketId,

        tag: finalTags.join(","),

      })
    ).unwrap();

    alert("FAQ Tag created successfully.");

    setTags([]);

    setTagInput("");

    onClose();

  } catch (err: any) {

    alert(err?.message || "Failed to create FAQ Tag");

  } finally {

    setLoading(false);

  }

};

  return (
    <div
      className="
      fixed
      inset-0
      bg-black/40
      flex
      items-center
      justify-center
      z-50
    "
    >
      <div
        className="
        bg-white
        rounded-xl
        shadow-xl
        w-full
        max-w-2xl
        p-6
      "
      >
        <div
          className="
          flex
          justify-between
          items-center
          mb-5
        "
        >
          <h2
            className="
            text-xl
            font-semibold
          "
          >
            Create FAQ Tag
          </h2>

          <button
            onClick={onClose}
            className="
            text-2xl
            text-gray-500
          "
          >
            ×
          </button>
        </div>

        {/* Title */}

        <div className="mb-4">
          <label
            className="
            block
            mb-2
            font-medium
          "
          >
            Title
          </label>

          <input
            value={ticket.title}
            readOnly
            className="
            w-full
            border
            rounded-lg
            px-3
            py-2
            bg-gray-100
          "
          />
        </div>

        {/* Description */}

        <div className="mb-4">
          <label
            className="
            block
            mb-2
            font-medium
          "
          >
            Description
          </label>

          <textarea
            value={ticket.description || ""}
            readOnly
            rows={4}
            className="
            w-full
            border
            rounded-lg
            px-3
            py-2
            bg-gray-100
          "
          />
        </div>

        {/* Resolution */}

        <div className="mb-4">
          <label
            className="
            block
            mb-2
            font-medium
          "
          >
            Resolution
          </label>

          <textarea
            value={ticket.remarks || ""}
            readOnly
            rows={4}
            className="
            w-full
            border
            rounded-lg
            px-3
            py-2
            bg-gray-100
          "
          />
        </div>

        {/* Tag */}

        <div className="mb-6">

  <label className="block mb-2 font-medium">

    Tags

  </label>

  <div className="tag-input-container">

    {tags.map((tag, index) => (

      <div
        key={index}
        className="tag-chip"
      >

        {tag}

        <button
          type="button"
          onClick={() => removeTag(index)}
        >
          ×
        </button>

      </div>

    ))}

    <input

      value={tagInput}

      onChange={(e) =>
        setTagInput(e.target.value)
      }

      onKeyDown={handleKeyDown}

      placeholder="Type tag and press Enter"

      className="tag-input"

    />

  </div>

</div>

        <div
          className="
          flex
          justify-end
          gap-3
        "
        >
          <button
            onClick={onClose}
            className="
            px-4
            py-2
            rounded-lg
            bg-gray-200
          "
          >
            Cancel
          </button>

          <button
            disabled={loading}
            onClick={handleCreate}
            className="
            px-4
            py-2
            rounded-lg
            bg-indigo-600
            text-white
          "
          >
            {loading ? "Creating..." : "Create FAQ"}
          </button>
        </div>
      </div>
    </div>
  );
};

export default CreateFAQModal;
