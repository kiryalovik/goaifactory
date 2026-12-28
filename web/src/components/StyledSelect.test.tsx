import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { StyledSelect } from "./StyledSelect";

const OPTIONS = [
  { value: "a", label: "Alpha" },
  { value: "b", label: "Beta" },
  { value: "c", label: "Gamma" },
];

describe("StyledSelect", () => {
  it("renders the selected label and opens on click", () => {
    render(
      <StyledSelect
        ariaLabel="My select"
        value="b"
        options={OPTIONS}
        onChange={vi.fn()}
      />,
    );

    const trigger = screen.getByRole("button", { name: "My select" });
    expect(trigger).toHaveTextContent("Beta");
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("listbox")).toBeInTheDocument();
    const options = screen.getAllByRole("option");
    expect(options.map((option) => option.textContent)).toEqual([
      "Alpha",
      "Beta",
      "Gamma",
    ]);
    expect(options[1]).toHaveAttribute("aria-selected", "true");
    expect(options[1]).toHaveClass("active");
    expect(options[1]).toHaveFocus();
  });

  it("changes value on option click and closes", () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <StyledSelect
        ariaLabel="My select"
        value="a"
        options={OPTIONS}
        onChange={onChange}
      />,
    );

    const trigger = screen.getByRole("button", { name: "My select" });
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("option", { name: "Gamma" }));

    expect(onChange).toHaveBeenCalledWith("c");
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();

    rerender(
      <StyledSelect
        ariaLabel="My select"
        value="c"
        options={OPTIONS}
        onChange={onChange}
      />,
    );
    expect(trigger).toHaveTextContent("Gamma");
  });

  it("supports keyboard navigation, Escape, and outside clicks", () => {
    const onChange = vi.fn();
    render(
      <div>
        <StyledSelect
          ariaLabel="My select"
          value="a"
          options={OPTIONS}
          onChange={onChange}
        />
        <button type="button">outside</button>
      </div>,
    );

    const trigger = screen.getByRole("button", { name: "My select" });
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    expect(screen.getByRole("listbox")).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Alpha" })).toHaveFocus();

    fireEvent.keyDown(screen.getByRole("option", { name: "Alpha" }), {
      key: "ArrowDown",
    });
    expect(screen.getByRole("option", { name: "Beta" })).toHaveFocus();
    fireEvent.keyDown(screen.getByRole("option", { name: "Beta" }), {
      key: "ArrowUp",
    });
    expect(screen.getByRole("option", { name: "Alpha" })).toHaveFocus();

    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();

    fireEvent.click(trigger);
    expect(screen.getByRole("listbox")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "outside" }));
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
  });

  it("does not open when disabled", () => {
    render(
      <StyledSelect
        ariaLabel="My select"
        value="a"
        options={OPTIONS}
        onChange={vi.fn()}
        disabled
      />,
    );

    const trigger = screen.getByRole("button", { name: "My select" });
    expect(trigger).toBeDisabled();
    fireEvent.click(trigger);
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
  });
});
