import { useCallback } from "react";

import { useAppDispatch, useAppSelector } from "../../hooks/useRedux";

import {
  fetchFAQTags,
  createFAQTag,
} from "../../store/slices/faqSlice";

import {
  FAQFilter,
  CreateFAQInput,
} from "../../types/faq";

export const useFAQ = () => {

  const dispatch = useAppDispatch();

  const {
    faqs,
    loading,
    error,
    filters,
  } = useAppSelector(
    (state) => state.faqs
  );

  const loadFAQTags = useCallback(
    async (filter?: FAQFilter) => {

      await dispatch(
        fetchFAQTags(filter)
      );

    },
    [dispatch],
  );

  const addFAQTag = useCallback(
    async (data: CreateFAQInput) => {

      return dispatch(
        createFAQTag(data)
      ).unwrap();

    },
    [dispatch],
  );

  return {

    faqs,

    loading,

    error,

    filters,

    fetchFAQTags: loadFAQTags,

    createFAQTag: addFAQTag,

  };

};