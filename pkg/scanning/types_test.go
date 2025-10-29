package scanning_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/danielhoward314/mini-scan/pkg/scanning"
)

var _ = Describe("NormalizeResponse", func() {
	var scan *scanning.Scan

	BeforeEach(func() {
		scan = &scanning.Scan{
			Ip:        "192.168.1.1",
			Port:      80,
			Service:   "http",
			Timestamp: 1234567890,
		}
	})

	Context("when DataVersion is V1", func() {
		BeforeEach(func() {
			scan.DataVersion = scanning.V1
		})

		It("should successfully convert response bytes to string", func() {
			scan.Data = map[string]interface{}{
				"response_bytes_utf8": []byte("Hello World"),
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal("Hello World"))
		})

		It("should handle empty byte array", func() {
			scan.Data = map[string]interface{}{
				"response_bytes_utf8": []byte{},
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(""))
		})

		It("should handle special characters and UTF-8", func() {
			scan.Data = map[string]interface{}{
				"response_bytes_utf8": []byte("Hello 🌎"),
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal("Hello 🌎"))
		})

		It("should return error when Data is not valid JSON", func() {
			scan.Data = []byte(`{{"malfored": "missing bracket"}`)

			_, err := scan.NormalizeResponse()

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("marshal v1 data"))
		})

		It("should return empty string when Data structure is incorrect", func() {
			scan.Data = map[string]interface{}{
				"wrong_field": "some value",
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(""))
		})
	})

	Context("when DataVersion is V2", func() {
		BeforeEach(func() {
			scan.DataVersion = scanning.V2
		})

		It("should successfully return response string", func() {
			scan.Data = map[string]interface{}{
				"response_str": "Test Response",
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal("Test Response"))
		})

		It("should handle empty string", func() {
			scan.Data = map[string]interface{}{
				"response_str": "",
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(""))
		})

		It("should handle special characters and UTF-8", func() {
			scan.Data = map[string]interface{}{
				"response_str": "Hello 🌎",
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal("Hello 🌎"))
		})

		It("should return error when Data is not valid JSON", func() {
			scan.Data = make(chan int)

			_, err := scan.NormalizeResponse()

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("marshal v2 data"))
		})

		It("should return empty string when Data structure is incorrect", func() {
			scan.Data = map[string]interface{}{
				"wrong_field": "some value",
			}

			result, err := scan.NormalizeResponse()

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(""))
		})
	})

	Context("when DataVersion is unknown", func() {
		It("should return error for invalid version number", func() {
			scan.DataVersion = 999
			scan.Data = map[string]interface{}{}

			_, err := scan.NormalizeResponse()

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("unknown data version: 999"))
		})
	})
})
