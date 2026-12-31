import { sharedState } from "../../utils/sharedState";

export const isCurrentUser = (u) =>
  Boolean(sharedState.currentUser?.username) &&
  sharedState.currentUser.username === u.username;

export const userSubtitle = (u) => {
  if (u.is_admin) return "Administrator • Full access";
  if (u.is_restricted_access) return "Restricted container scope";
  return "All containers";
};
