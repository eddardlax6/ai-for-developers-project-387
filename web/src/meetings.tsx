import { createRoot } from "react-dom/client";
import { MeetingTypeCatalog } from "./MeetingTypeCatalog";

const mount = document.getElementById("meeting-types");
if (!mount) {
  throw new Error("В meetings.html нет узла #meeting-types");
}

createRoot(mount).render(<MeetingTypeCatalog />);
