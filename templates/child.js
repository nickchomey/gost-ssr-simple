export default function Child(overrides = {}) {
    const context = {
        title: "Child Page",
        left: Super(`Child Left Sidebar`, {
            separator: '\n<hr class="left-divider">\n'
        }),
        right: Super(Esc`<div>${`Child Right <escape> Panel`}</div>`, {
            beforeParent: false
        }),
        ...overrides
    };

    return Extend("base", context);
}
