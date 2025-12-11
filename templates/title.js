export default function Title(item = "Default Title") {
    // Convert array tuples (from Object.entries) to string, or use item directly if it's a string
    const value = Array.isArray(item) ? item[1] : item;
    const text = String(value || "").toUpperCase();

    return Esc`
<title>Escaped: ${text} </title>
<title>Raw:     ${Raw(text)} </title>
`;
}