import { createRoot } from "react-dom/client";
import { BookingCalendar } from "./BookingCalendar";

const mount = document.getElementById("booking");
if (!mount) {
  throw new Error("В booking.html нет узла #booking");
}

const meetingTypeId = new URLSearchParams(window.location.search).get("type");

createRoot(mount).render(<BookingCalendar meetingTypeId={meetingTypeId} />);
