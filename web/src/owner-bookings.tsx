import { createRoot } from "react-dom/client";
import { OwnerBookings } from "./OwnerBookings";

const mount = document.getElementById("owner-bookings");
if (!mount) {
  throw new Error("В owner.html нет узла #owner-bookings");
}

createRoot(mount).render(<OwnerBookings />);
