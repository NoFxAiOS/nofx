import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { FAQLayout } from './FAQLayout'

// Mock the data and components
vi.mock('../../data/faqData', () => ({
  faqCategories: [
    {
      id: 'cat1',
      title: 'Category 1',
      items: [
        { id: 'item1', question: 'What is NOFX?', answer: 'It is a platform.' },
        { id: 'item2', question: 'How to use it?', answer: 'Follow the guide.' },
      ],
    },
  ],
  faqItemSearchText: (item: any) => item.question + ' ' + item.answer,
}))

vi.mock('./FAQSearchBar', () => ({
  FAQSearchBar: ({ searchTerm, onSearchChange }: any) => (
    <input
      type="text"
      value={searchTerm}
      onChange={(e) => onSearchChange(e.target.value)}
      placeholder="Search FAQ"
    />
  ),
}))

vi.mock('./FAQSidebar', () => ({
  FAQSidebar: () => <div data-testid="faq-sidebar" />,
}))

vi.mock('./FAQContent', () => ({
  FAQContent: ({ categories }: any) => (
    <div data-testid="faq-content">
      {categories.map((cat: any) => (
        <div key={cat.id}>
          {cat.items.map((item: any) => (
            <div key={item.id}>{item.question}</div>
          ))}
        </div>
      ))}
    </div>
  ),
}))

vi.mock('../common/DeepVoidBackground', () => ({
  DeepVoidBackground: ({ children, className }: any) => (
    <div className={className}>{children}</div>
  ),
}))

describe('FAQLayout', () => {
  it('filters questions correctly with padded input', () => {
    render(<FAQLayout />)
    const input = screen.getByPlaceholderText('Search FAQ')

    // Exact match with spaces
    fireEvent.change(input, { target: { value: '  What is NOFX?  ' } })
    expect(screen.getByText('What is NOFX?')).toBeInTheDocument()
    expect(screen.queryByText('How to use it?')).not.toBeInTheDocument()

    // Mixed case
    fireEvent.change(input, { target: { value: 'wHaT iS' } })
    expect(screen.getByText('What is NOFX?')).toBeInTheDocument()

    // Spaces alone should show everything
    fireEvent.change(input, { target: { value: '   ' } })
    expect(screen.getByText('What is NOFX?')).toBeInTheDocument()
    expect(screen.getByText('How to use it?')).toBeInTheDocument()
  })

  it('shows empty state and allows clearing', () => {
    render(<FAQLayout />)
    const input = screen.getByPlaceholderText('Search FAQ')

    fireEvent.change(input, { target: { value: 'nonexistent' } })
    expect(screen.getByText(/No matching questions for “nonexistent”/)).toBeInTheDocument()

    const clearButton = screen.getByRole('button', { name: /Clear search results/i })
    fireEvent.click(clearButton)

    expect(input).toHaveValue('')
    expect(screen.getByText('What is NOFX?')).toBeInTheDocument()
    expect(screen.getByText('How to use it?')).toBeInTheDocument()
    expect(document.activeElement).toBe(input)
  })
})