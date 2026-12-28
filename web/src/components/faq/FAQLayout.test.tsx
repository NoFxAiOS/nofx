import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { FAQLayout } from './FAQLayout'

// Mock IntersectionObserver for jsdom
beforeEach(() => {
  class MockIntersectionObserver {
    observe = vi.fn()
    unobserve = vi.fn()
    disconnect = vi.fn()
    constructor() {}
  }
  vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
})

describe('FAQLayout', () => {
  it('shows all FAQ items when search is empty', () => {
    render(<FAQLayout />)
    // Should show the first FAQ question (appears in both sidebar and content)
    const elements = screen.getAllByText(/What is NOFX/i)
    expect(elements.length).toBeGreaterThan(0)
  })

  it('finds FAQ items when searching with padded spaces', () => {
    render(<FAQLayout />)
    const searchInput = screen.getByLabelText('Search FAQ')
    
    // Simulate pasting "  What is NOFX?  " with spaces
    fireEvent.change(searchInput, { target: { value: '  What is NOFX?  ' } })
    
    // Should still find the question despite the padding
    const elements = screen.getAllByText(/What is NOFX/i)
    expect(elements.length).toBeGreaterThan(0)
  })

  it('finds FAQ items with mixed case search', () => {
    render(<FAQLayout />)
    const searchInput = screen.getByLabelText('Search FAQ')
    
    fireEvent.change(searchInput, { target: { value: 'WHAT IS NOFX' } })
    
    const elements = screen.getAllByText(/What is NOFX/i)
    expect(elements.length).toBeGreaterThan(0)
  })

  it('shows all items for spaces-only search', () => {
    render(<FAQLayout />)
    const searchInput = screen.getByLabelText('Search FAQ')
    
    fireEvent.change(searchInput, { target: { value: '   ' } })
    
    // Spaces-only should show all items (treated as empty)
    const elements = screen.getAllByText(/What is NOFX/i)
    expect(elements.length).toBeGreaterThan(0)
  })

  it('clears search when clear button is clicked', () => {
    render(<FAQLayout />)
    const searchInput = screen.getByLabelText('Search FAQ')
    
    // Type something that won't match
    fireEvent.change(searchInput, { target: { value: 'xyz123' } })
    
    // Should show no results
    expect(screen.getByText(/No matching questions/i)).toBeInTheDocument()
    
    // Click clear button
    const clearButton = screen.getByLabelText('Clear search')
    fireEvent.click(clearButton)
    
    // Search should be cleared and items should be visible again
    expect(searchInput).toHaveValue('')
    const elements = screen.getAllByText(/What is NOFX/i)
    expect(elements.length).toBeGreaterThan(0)
  })

  it('clear button is accessible with aria-label', () => {
    render(<FAQLayout />)
    const searchInput = screen.getByLabelText('Search FAQ')
    
    // Type something to make clear button appear
    fireEvent.change(searchInput, { target: { value: 'test' } })
    
    // Clear button should have accessible name
    const clearButton = screen.getByLabelText('Clear search')
    expect(clearButton).toBeInTheDocument()
  })
})
