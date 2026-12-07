import { useMutation } from "@tanstack/react-query";

import { pb } from "@utils/pb";

export const useUpdateSetting = () => {
  return useMutation({
    mutationFn: async () => {
      //mutation here
      await pb;
    },
    onSuccess: () => {}
  });
};
