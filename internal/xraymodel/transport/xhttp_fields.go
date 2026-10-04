package transport

// CloneXHTTPSettings detaches the XHTTP carrier's mutable optional values.
func CloneXHTTPSettings(settings XHTTPSettings) XHTTPSettings {
	clone := settings
	clone.Host = cloneXHTTPValue(settings.Host)
	clone.Path = cloneXHTTPValue(settings.Path)
	if settings.Headers != nil {
		headers := make(map[string]string, len(*settings.Headers))
		for key, value := range *settings.Headers {
			headers[key] = value
		}
		clone.Headers = &headers
	}
	clone.XPaddingBytes = cloneXHTTPValue(settings.XPaddingBytes)
	clone.XPaddingObfsMode = cloneXHTTPValue(settings.XPaddingObfsMode)
	clone.XPaddingKey = cloneXHTTPValue(settings.XPaddingKey)
	clone.XPaddingHeader = cloneXHTTPValue(settings.XPaddingHeader)
	clone.XPaddingPlacement = cloneXHTTPValue(settings.XPaddingPlacement)
	clone.XPaddingMethod = cloneXHTTPValue(settings.XPaddingMethod)
	clone.SessionIDPlacement = cloneXHTTPValue(settings.SessionIDPlacement)
	clone.SessionIDKey = cloneXHTTPValue(settings.SessionIDKey)
	clone.SessionIDTable = cloneXHTTPValue(settings.SessionIDTable)
	clone.SessionIDLength = cloneXHTTPValue(settings.SessionIDLength)
	clone.SeqPlacement = cloneXHTTPValue(settings.SeqPlacement)
	clone.SeqKey = cloneXHTTPValue(settings.SeqKey)
	clone.UplinkDataPlacement = cloneXHTTPValue(settings.UplinkDataPlacement)
	clone.UplinkDataKey = cloneXHTTPValue(settings.UplinkDataKey)
	clone.UplinkHTTPMethod = cloneXHTTPValue(settings.UplinkHTTPMethod)
	clone.UplinkChunkSize = cloneXHTTPValue(settings.UplinkChunkSize)
	clone.NoGRPCHeader = cloneXHTTPValue(settings.NoGRPCHeader)
	clone.NoSSEHeader = cloneXHTTPValue(settings.NoSSEHeader)
	clone.ScMaxEachPostBytes = cloneXHTTPValue(settings.ScMaxEachPostBytes)
	clone.ScMinPostsIntervalMs = cloneXHTTPValue(settings.ScMinPostsIntervalMs)
	clone.ScMaxBufferedPosts = cloneXHTTPValue(settings.ScMaxBufferedPosts)
	clone.ScStreamUpServerSecs = cloneXHTTPValue(settings.ScStreamUpServerSecs)
	clone.ServerMaxHeaderBytes = cloneXHTTPValue(settings.ServerMaxHeaderBytes)
	return clone
}

func cloneXHTTPValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

// Map returns the complete rendered fields as detached values for Compiler's
// composition with the separately rendered XMUX object.
func (settings XHTTPSettingsJSON) Map() map[string]any {
	result := map[string]any{"mode": settings.Mode}
	if settings.Host != nil {
		result["host"] = *settings.Host
	}
	if settings.Path != nil {
		result["path"] = *settings.Path
	}
	if settings.Headers != nil {
		headers := make(map[string]string, len(*settings.Headers))
		for key, value := range *settings.Headers {
			headers[key] = value
		}
		result["headers"] = headers
	}
	if settings.XPaddingBytes != nil {
		result["xPaddingBytes"] = settings.XPaddingBytes.Value()
	}
	if settings.XPaddingObfsMode != nil {
		result["xPaddingObfsMode"] = *settings.XPaddingObfsMode
	}
	if settings.XPaddingKey != nil {
		result["xPaddingKey"] = *settings.XPaddingKey
	}
	if settings.XPaddingHeader != nil {
		result["xPaddingHeader"] = *settings.XPaddingHeader
	}
	if settings.XPaddingPlacement != nil {
		result["xPaddingPlacement"] = *settings.XPaddingPlacement
	}
	if settings.XPaddingMethod != nil {
		result["xPaddingMethod"] = *settings.XPaddingMethod
	}
	if settings.SessionIDPlacement != nil {
		result["sessionIDPlacement"] = *settings.SessionIDPlacement
	}
	if settings.SessionIDKey != nil {
		result["sessionIDKey"] = *settings.SessionIDKey
	}
	if settings.SessionIDTable != nil {
		result["sessionIDTable"] = *settings.SessionIDTable
	}
	if settings.SessionIDLength != nil {
		result["sessionIDLength"] = settings.SessionIDLength.Value()
	}
	if settings.SeqPlacement != nil {
		result["seqPlacement"] = *settings.SeqPlacement
	}
	if settings.SeqKey != nil {
		result["seqKey"] = *settings.SeqKey
	}
	if settings.UplinkDataPlacement != nil {
		result["uplinkDataPlacement"] = *settings.UplinkDataPlacement
	}
	if settings.UplinkDataKey != nil {
		result["uplinkDataKey"] = *settings.UplinkDataKey
	}
	if settings.UplinkHTTPMethod != nil {
		result["uplinkHTTPMethod"] = *settings.UplinkHTTPMethod
	}
	if settings.UplinkChunkSize != nil {
		result["uplinkChunkSize"] = settings.UplinkChunkSize.Value()
	}
	if settings.NoGRPCHeader != nil {
		result["noGRPCHeader"] = *settings.NoGRPCHeader
	}
	if settings.NoSSEHeader != nil {
		result["noSSEHeader"] = *settings.NoSSEHeader
	}
	if settings.ScMaxEachPostBytes != nil {
		result["scMaxEachPostBytes"] = settings.ScMaxEachPostBytes.Value()
	}
	if settings.ScMinPostsIntervalMs != nil {
		result["scMinPostsIntervalMs"] = settings.ScMinPostsIntervalMs.Value()
	}
	if settings.ScMaxBufferedPosts != nil {
		result["scMaxBufferedPosts"] = *settings.ScMaxBufferedPosts
	}
	if settings.ScStreamUpServerSecs != nil {
		result["scStreamUpServerSecs"] = settings.ScStreamUpServerSecs.Value()
	}
	if settings.ServerMaxHeaderBytes != nil {
		result["serverMaxHeaderBytes"] = *settings.ServerMaxHeaderBytes
	}
	return result
}
