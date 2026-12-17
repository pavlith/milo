export type RecordPagePlacement = "full" | "beside" | "center";

export function recordPageAction(placement: RecordPagePlacement): string {
    switch (placement) {
        case "full": return "open";
        case "beside": return "record-page-beside";
        case "center": return "record-page-center";
        default: throw Error("Invalid record page placement");
    }
}
