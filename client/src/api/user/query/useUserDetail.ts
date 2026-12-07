import { useQuery } from "@tanstack/react-query";

import { pb } from "@utils/pb";

export const useUserDetail = (userId?: string) => {
  return useQuery({
    queryKey: ["user-detail", userId],
    queryFn: async () => {
      const records = await pb.collection("users").getOne(userId!);
      return records;
    },
    enabled: !!userId
  });
};
